---
id: dbmlp-l-3.1c
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-3.1]
lang: en
title: Compare blue-green and canary release decisions
summary: Match rollout strategy to operational constraints, identify what each strategy can reveal, and prepare a safe cutover.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/serve-multiple-models-to-serving-endpoint
    title: Serve multiple models to a model serving endpoint
    checked: '2026-12-19'
    expect: [traffic split, endpoint]
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-pre-deployment-validation
    title: Model Serving pre-deployment validation
    checked: '2026-12-19'
    expect: [validate a model before deploying, supported JSON format]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A travel company has a seasonal demand model that serves booking recommendations. The candidate passed offline evaluation, but the next deployment overlaps a major holiday traffic peak. The team must choose between switching all traffic at once or gradually moving a measured share. They also need to know which tests can run before release and which risks only appear under real load.
:::

## What you need to know

### Blue-green makes a prepared replacement available

In a blue-green design, the current serving path remains available while a separate candidate path is prepared. After the candidate passes checks, traffic is switched to it. The prior path provides a route back if a severe issue appears. This strategy is useful when the team can provision or maintain two paths and needs a straightforward cutover decision.

Blue-green deployment does not inherently mean that both versions receive a gradual percentage of live traffic. The implementation may route all production requests to one path at a time. It can reduce the time required to restore the previous version, but it does not limit the initial exposure if the switch is complete. A team must verify that the old path remains operational and that the switch mechanism is reliable.

The serving endpoint configuration can include multiple served entities and traffic routing controls. The exact design depends on the endpoint's supported configuration. When using an endpoint with multiple model versions, confirm that both entities are healthy and that the traffic allocation adds up as intended. A deployment automation bundle or API should record the desired state so a manual change does not become an undocumented production configuration.

### Canary exposes a measured share to the candidate

A canary sends a limited share of requests to the candidate while the current version handles the rest. The release owner observes both versions during the same period. This improves comparison because both entities see contemporaneous traffic. It also limits the candidate's initial reach. The team can raise the share after evidence meets its release criteria.

Canary evaluation is harder when the candidate receives too few requests, labels arrive late, or the request mix differs by routing. Ensure the split does not direct only one geography or customer tier to the candidate unless that targeting is intentional. If traffic allocation is randomized or otherwise representative, document its behavior. Compare metrics over matched time windows and consider the population each entity receives.

### Pre-deployment validation catches a different class of problems

Pre-deployment validation checks aspects of an endpoint and model configuration before full serving use. It can reveal configuration, dependency, or model loading problems before a release reaches production traffic. It does not replace evaluation on representative data or a live rollout observation. A candidate can load correctly and still make poor predictions.

Use a layered release process. First run unit tests for preprocessing and prediction functions. Then run integration tests for the saved artifact, feature inputs, and request interface. Validate the serving configuration and permissions. Evaluate the model with a held-out dataset. Finally, choose blue-green or canary based on the risk, capacity, and time available. Each stage answers a different question.

| Decision factor | Blue-green | Canary |
|---|---|---|
| Candidate exposure | Usually a full switch at cutover | Starts with a limited traffic share |
| Comparison | Often before-and-after unless both paths are measured | Can compare versions during the same period |
| Rollback | Route back to retained prior path | Reduce candidate share or route all traffic back |
| Resource need | May require a second ready path | Requires both entities to serve concurrently |
| Main evidence gap | Full exposure may happen before user impact is clear | Low candidate volume may make results inconclusive |

## How it works in practice

The release review begins with a model card or change record that lists the candidate version, training data range, evaluation metrics, known limits, and endpoint contract. The team compares the candidate with the current version on a held-out set and tests representative requests against a test endpoint. They validate permissions and inspect the endpoint's pre-deployment validation results.

For blue-green, the team provisions the replacement path, verifies its health, and confirms that the prior version can still be selected. They schedule the routing change during a staffed window. The operator tests a request after cutover and watches serving metrics. The prior path remains available until the observation period is complete.

For a canary, the team keeps both entities active and starts with a conservative allocation. They monitor request volume by entity, latency, failures, prediction distributions, and business quality measures as labels mature. They define how many requests and how much time are needed before expanding exposure. If an urgent safety condition occurs, the operator moves traffic back without waiting for a full quality analysis.

```text
Release gates
1. Saved model loads in a clean environment.
2. Unit and integration checks pass for preprocessing and request schema.
3. Offline evaluation meets the agreed business threshold.
4. Endpoint validation and permission checks pass.
5. Canary or cutover begins with an owner, dashboard, and rollback action.
6. Final release decision records the metrics and model version.
```

The release owner documents why the strategy fits the incident risk and operating capacity. A low-risk internal recommender may tolerate a faster switch. A high-impact decision system may need a longer canary, delayed-label analysis, and approval from a model risk owner. The strategy is a control for exposure, not a substitute for domain governance.

:::predict The team has two complete environments and can switch the production route in one operation. It proposes sending all requests to the new environment after a smoke test. What risk would a staged canary address?
A staged canary limits how many live requests encounter a defect before operators can react. The proposed blue-green switch keeps the previous environment available for reversal, but every request after the switch can encounter the defect until traffic moves back. For example, at 1,000 requests per minute, a two-minute detection interval exposes about 2,000 requests after a full switch. At a steady 5% allocation, about 100 reach the candidate in that interval. The smaller sample may take longer to reveal rare problems, so choose an observation rule as well as a traffic fraction.
:::

```oca-lab
{
  "id": "dbmlp-3.1c-review",
  "type": "branch",
  "title": "Rehearse a traffic reversal",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Both environments pass health checks. What should the operator verify before switching the route?",
      "choices": [
        {
          "label": "Send a representative request to each and identify its serving version.",
          "verdict": "best",
          "outcome": "The team has a tested destination in each direction.",
          "explain": "A health response alone does not demonstrate that either model accepts the client payload.",
          "next": "second"
        },
        {
          "label": "Retire the old environment to save capacity before switching.",
          "verdict": "avoid",
          "outcome": "The immediate return route disappears.",
          "explain": "Rebuilding the old environment would add recovery time during a failed cutover."
        }
      ]
    },
    "second": {
      "prompt": "After cutover the agreed error limit is breached. The runbook calls for reversal. How should the operator confirm recovery?",
      "choices": [
        {
          "label": "Save the old routing configuration without applying it.",
          "verdict": "avoid",
          "outcome": "Traffic continues to reach the failing version.",
          "explain": "A saved configuration supports recovery only when it is applied and verified."
        },
        {
          "label": "Restore the prior route and verify response versions and client error rates.",
          "verdict": "best",
          "outcome": "The recovery record includes the client outcome.",
          "explain": "Route configuration and actual responses together show which version handled requests after reversal."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Calling any two-version deployment a canary.** A canary includes controlled candidate exposure to live traffic.
- **Assuming blue-green limits exposure.** A complete traffic switch may expose every request at once.
- **Treating a successful validation as proof of model quality.** It does not establish business performance.
- **Comparing unmatched periods.** Control for traffic volume, seasonality, and request mix.
- **Removing the old path before rollback is tested.** Keep it available until release risk is accepted.
- **Expanding traffic when the sample is inconclusive.** Wait for the agreed evidence threshold or record uncertainty.
:::

:::exam-lens Exam focus
- Compare blue-green and canary by routing behavior and exposure.
- Select a rollout based on risk, traffic, and operational capability.
- Explain what pre-deployment validation can and cannot establish.
- Combine offline evaluation, interface testing, endpoint checks, and live evidence.
- Retain a documented rollback action and prior model path.
:::

## Summary

- Blue-green prepares a replacement path and switches traffic at cutover.
- Canary increases exposure gradually while both entities can be compared.
- Pre-deployment checks complement, but do not replace, evaluation.
- A useful rollout has defined signals, sample thresholds, owners, and rollback steps.
- Keep the prior serving path available until the release is accepted.
