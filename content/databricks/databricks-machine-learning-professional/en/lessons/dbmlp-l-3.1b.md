---
id: dbmlp-l-3.1b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-3.1]
lang: en
title: Plan canary exposure and rollback for a serving endpoint
summary: Shape a canary rollout around traffic, health evidence, and a tested rollback path.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/serve-multiple-models-to-serving-endpoint
    title: Serve multiple models to a model serving endpoint
    checked: '2026-12-19'
    expect: [traffic split, served entity]
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/metrics-export-serving-endpoint
    title: Export metrics from a serving endpoint
    checked: '2026-12-19'
    expect: [latency, request rate]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A lending company needs to replace a model that assigns application risk. A full endpoint replacement would affect every request at once, and offline validation cannot reveal every production issue. The release owner proposes a small canary, but the team has not defined what to measure or who can stop the rollout. This lesson turns the proposal into a staged release with an explicit rollback decision.
:::

## What you need to know

### A canary limits exposure while collecting live evidence

A canary sends a controlled portion of live requests to a candidate while the current version continues to serve the rest. The candidate may be configured as another served entity on a Databricks Model Serving endpoint. A traffic split determines the portion directed to each entity. The split is a routing control. It does not by itself prove that the candidate is safe.

Start with a small share that is large enough to yield useful request counts within the observation period. At very low traffic, a handful of unusual requests can dominate measured error rates. At very high traffic, an undetected defect can cause material harm before the team sees a signal. Estimate the candidate exposure as request volume multiplied by the candidate's traffic fraction and duration. Compare that estimate with the team's risk tolerance.

Use the same endpoint contract for both versions when possible. A request accepted by one model should not fail because the candidate expects a different field or data type. If the interface changes, test the client and endpoint integration before the canary. Otherwise, a rollout combines model quality risk with request compatibility risk and makes failures harder to diagnose.

### Define evidence before shifting traffic

Choose both safety metrics and model quality measures. Endpoint latency, request rate, and errors can identify infrastructure or serving regressions. Model-level measures such as fraud capture, approval rate, or calibrated risk require appropriate labels or a trustworthy proxy. Inference tables can support later comparisons when they capture requests and responses, but labels may arrive after the initial rollout window.

Set a baseline from the current entity. Compare candidate and current behavior over similar time windows and traffic conditions. Include total requests and the number routed to each entity. A candidate with two errors out of ten requests should not be judged like one with two errors out of a million. Use confidence intervals or minimum sample thresholds in the evaluation process when the decision depends on rates.

Metrics need a named owner and an action. Define a stop condition for rising endpoint errors, a latency ceiling, a critical change in prediction distribution, or a confirmed business metric regression. Define who may change traffic and who must be notified. A dashboard without an operator and a response procedure is not a release control.

### A rollback is a planned traffic change

The serving endpoint can route traffic back to the known-good entity by changing the split or removing the candidate entity from active traffic. Keep the prior model and its configuration available during the observation window. Confirm that rollback credentials, endpoint permissions, and deployment automation work before release day. A rollback that depends on a person discovering a missing permission during an incident is not ready.

Rollback criteria should distinguish a confirmed candidate defect from temporary noise. For severe safety signals, stop immediately. For noisy quality metrics, pause further traffic increases and investigate. Record the model version, configuration, traffic allocation, metric window, and decision. This makes later review possible and avoids treating an informal chat decision as release evidence.

| Choice | Traffic behavior | Best use | Main risk |
|---|---|---|---|
| Canary | Gradually increases candidate share | Compare live behavior before broad exposure | Low sample volume can obscure rare failures |
| Blue-green | Switches traffic from old path to new path | Fast cutover with a ready previous path | Most users may receive the new model immediately |
| Shadow evaluation | Evaluates candidate without affecting responses | Check request compatibility and prediction behavior | Does not prove user-facing latency or outcome quality |

## How it works in practice

Before a change window, the release owner checks offline evaluation, endpoint compatibility, and permissions. The team records the current entity's model version and baseline metrics. They add the candidate entity and begin with a small allocation. A written runbook names the metric dashboard, minimum request count, observation period, stop conditions, and operator authorized to alter traffic.

```text
Change record:
  endpoint: credit-risk-prod
  current entity: risk-model-v12
  candidate entity: risk-model-v13
  initial candidate allocation: 5 percent
  minimum candidate requests before expansion: 1000
  stop: any sustained endpoint error increase or confirmed policy regression
  next step: compare candidate and current metrics, then raise allocation only by approval
```

The exact allocation is a release decision, not a universal Databricks default. The operator uses the serving endpoint configuration supported by the workspace and API version, then verifies the resulting served entities and traffic split. They send representative requests to confirm that the endpoint returns the expected response shape. They also inspect exported serving metrics for latency and errors.

At the end of the observation window, the team checks whether both entities received enough requests. If the sample is too small, they hold the current split instead of claiming success. If system metrics remain healthy and quality evidence is acceptable, an authorized operator increases the candidate share. Each increase creates a new observation period. The team records the time and configuration so that the comparison remains meaningful.

If the candidate triggers a stop condition, the operator moves traffic back to the existing entity and confirms the routing change with a test request. They preserve logs and inference records needed to investigate. The candidate is not deleted until its issue is understood and the release decision is documented. If the issue is only a serving capacity problem, the team can assess capacity separately from model quality.

:::predict A canary plan calls for 200 successful requests from each client type. After an hour there are 900 web successes and 12 mobile successes. Can the operator increase exposure?
Keep the current allocation within its approved time limit or follow the documented fallback when that limit expires. Web traffic cannot satisfy the mobile evidence requirement. Check routing and mobile demand before extending the window.
:::

:::warning Common pitfalls
- **Increasing traffic on a schedule without checking evidence.** Each increase should follow a review of the defined signals.
- **Treating a small sample as proof of equal performance.** Wait for the minimum volume or record that the result is inconclusive.
- **Watching only endpoint health.** Healthy infrastructure can serve a model with poor predictions.
- **Changing the model interface during the rollout.** Test contract changes before mixing them with candidate evaluation.
- **Deleting the old entity immediately.** Retain a known-good route until the release window closes.
- **Using an alert with no responder.** Assign the operator and the action before exposing traffic.
:::

:::exam-lens Exam focus
- Explain how a traffic split enables gradual exposure to a candidate entity.
- Distinguish canary, blue-green, and shadow evaluation by their traffic behavior.
- Combine serving health evidence with model quality evidence.
- Define minimum evidence and stop conditions before increasing allocation.
- Keep rollback as an available and tested routing action.
:::

## Summary

- A canary limits candidate exposure while collecting evidence under live traffic.
- Traffic allocation alone does not establish model quality.
- Compare candidate and current entities using sufficient requests and relevant windows.
- Watch endpoint metrics and model outcomes as separate signal groups.
- Plan the operator, stop conditions, and rollback path before the change window.
