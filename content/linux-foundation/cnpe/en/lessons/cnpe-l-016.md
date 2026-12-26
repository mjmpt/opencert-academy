---
id: cnpe-l-016
exam: cnpe
exam_version: Current CNCF CNPE curriculum, unversioned
objective_ids:
- cnpe-2.3
lang: en
title: Shape canary exposure with observable rollout steps
summary: Advance a release through measured canary stages and stop when evidence crosses a defined limit.
origin: ai-draft
sources:
- url: https://argo-rollouts.readthedocs.io/en/stable/concepts/
  title: Argo Rollouts concepts
  checked: '2026-12-13'
  expect:
  - subset of users to the new version
  - exact number of stages and percentages of traffic
- url: https://argo-rollouts.readthedocs.io/en/stable/features/canary/
  title: Argo Rollouts canary strategy
  checked: '2026-12-13'
  expect:
  - Each step will be evaluated before the new ReplicaSet is promoted
- url: https://kubernetes.io/docs/concepts/services-networking/service/
  title: Kubernetes Services
  checked: '2026-12-13'
  expect:
  - The set of Pods targeted by a Service is usually determined by a selector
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
A healthcare scheduling platform is replacing a request-routing component used by clinics in several regions. A full cutover would affect every appointment search at once, while an internal-only test would miss differences in real request volume and dependency behavior. The platform team plans to expose a small cohort first, evaluate latency and error signals, then increase exposure only while the evidence remains acceptable.
:::

## What you need to know

### Canary limits initial exposure

A canary deployment serves some requests from a new version while the existing version continues to serve the rest. The first stage limits the population affected if the candidate is defective. Later stages increase exposure after checks pass. The pattern is most useful when a platform can observe the candidate under representative production conditions and can rapidly stop or reverse the rollout.

Do not equate the number of candidate Pods with an exact percentage of user requests. With basic canary scaling, traffic can be uneven because requests vary in duration, clients reuse connections, and replicas receive different load. Ingress controllers and service meshes can provide more precise splitting, including routing based on headers or other request attributes. The selected traffic mechanism defines what the configured weight actually means.

### A rollout step is a decision point

Argo Rollouts lets an operator describe canary steps, such as changing the candidate replica count or setting a traffic weight, then pausing or running analysis. A step sequence is not useful by itself. Each stage needs an observation window, meaningful signals, an owner for manual checks when needed, and a defined response to failure. If the controller advances before metrics have enough samples, the sequence may create the appearance of control without dependable evidence.

Analysis can query a metrics provider or execute a defined check. The result should reflect the current rollout and the service’s user impact. For a scheduling API, useful signals could include request error ratio, latency percentiles, and a domain-specific success metric such as completed search responses. Baselines should account for normal variation by region and time. A global average can hide a severe regression in a low-volume clinic region.

### Stop, abort, and rollback are different actions

A pause holds progression while an operator reviews evidence. Aborting declares that the candidate should not continue and returns the rollout toward the stable version according to its strategy. Rolling back a Git change changes the declared desired revision, but the controller still reconciles resources and traffic. Teams should know which action their delivery process expects and where to find the resulting status.

Failure handling needs thresholds and ownership. If an analysis query is unavailable, the team should not assume the release is healthy. It can hold the rollout, alert the on-call owner, and investigate whether the problem is the application or the measurement system. If error thresholds are exceeded, stop additional exposure immediately. Preserve rollout events, application logs, and metric windows so the incident review can correlate the change with observed behavior.

### Canary compared with blue-green

Both strategies keep a previous version available during transition, but their traffic patterns differ. Blue-green usually presents the candidate through a preview Service and then switches the active Service. Canary progressively directs some traffic to the new ReplicaSet. Canary reduces the size of the first production exposure, while blue-green provides a more distinct pre-switch validation point. Neither strategy guarantees safety when shared schemas, queues, or external effects are incompatible.

| Decision | Canary | Blue-green |
|---|---|---|
| First production exposure | A configured fraction or cohort | Usually none until the active route switches |
| Candidate validation | Under staged production traffic and analysis | Through a preview route before promotion |
| Traffic control | Steps, weights, or replica proportions | Discrete active Service change |
| Common constraint | Accurate routing and useful sample sizes | Extra capacity and version compatibility |

### Metrics must match the decision

Before rollout, define a control group or baseline and decide which signals can block promotion. Latency should be compared at a useful percentile, not only an average that hides slow requests. Error ratio should use a denominator large enough to be informative. A business metric needs a clear definition and reliable instrumentation. Avoid adding a threshold after the rollout starts because it weakens the change record and invites inconsistent judgment.

An automated analysis result is only as good as its query, window, and provider. Verify the query against known healthy and unhealthy examples where possible. Record whether missing data is treated as an error, inconclusive result, or success. For a safety-related service, a missing metric should normally hold progression until the owner determines why evidence is absent.

## How it works in practice

The scheduling team begins with a rollout plan that sends a small share to the candidate, pauses, and evaluates a monitoring query. The following fragment illustrates the intent. The traffic weight syntax depends on the configured traffic router, so the team validates it against the installed Argo Rollouts integration before use.

```yaml
apiVersion: argoproj.io/v1alpha1
kind: Rollout
metadata:
  name: appointment-router
spec:
  replicas: 10
  selector:
    matchLabels:
      app: appointment-router
  template:
    metadata:
      labels:
        app: appointment-router
    spec:
      containers:
      - name: router
        image: registry.example.invalid/appointment-router:2026.12.13
        ports:
        - name: http
          containerPort: 8080
  strategy:
    canary:
      steps:
      - setWeight: 5
      - pause: {}
      - analysis:
          templates:
          - templateName: appointment-health
      - setWeight: 20
      - pause: {}
```

The team confirms the active Service selector and the controller’s routing integration before applying the release. They also check that the analysis template reads the correct cluster, service, and rollout labels. A dashboard panel alone does not affect progression; it becomes a gate only when the rollout analysis is wired to it or an operator explicitly pauses and approves the next step.

At the first stage, the on-call engineer checks that enough candidate requests have arrived to evaluate the selected time window. They compare candidate and baseline error ratios by region, inspect latency percentiles, and review logs for a new failure signature. If the sample is too small, they hold the rollout instead of treating a zero-error sample as proof. If the signals pass their pre-agreed thresholds, the next weight can be applied.

After the increase, the same signals are evaluated again. A rise in scheduling failures in one region should stop further advancement even if the global service metric remains normal. The operator records the rollout revision, time of the weight change, metric query window, and decision. If the candidate is implicated, the operator aborts or otherwise restores the stable version through the documented control path, then verifies that traffic returns and candidate Pods stop receiving the intended share.

```sh
kubectl get rollout appointment-router
kubectl describe rollout appointment-router
kubectl get pods -l app=appointment-router -o wide
kubectl get events --sort-by=.lastTimestamp
```

These commands help inspect Kubernetes objects and events; they do not prove that the configured traffic percentage is functioning. Verify traffic through the router’s own metrics or access logs. Once the candidate reaches the final stage, continue observing it for the agreed period. Completion should include the rollout status, the final stable revision, and evidence that old replicas were handled as intended.

### Diagnostic follow-up: do not advance on an empty sample

The canary has received a five percent traffic weight, but only two candidate requests arrived in the observation window and neither failed. The zero-error observation is too small to establish that the candidate meets its threshold. Hold the rollout, verify the traffic router's metrics or access logs, and compare the candidate's sample count with the pre-agreed minimum. Do not increase weight just because the observed error count is zero.

If enough requests arrive and the error ratio exceeds the agreed threshold in one region, stop advancement even if global metrics remain normal. Capture weight, revision, region, query window, sample count, error ratio, and the failure signature. Use the documented abort or stable-version path and verify traffic returns to the stable version. Continue observation only after the service owner agrees that the candidate is safe to evaluate again.

:::predict At five percent weight, the candidate has two requests and zero errors, below the agreed sample minimum. What is the correct rollout decision, and what should be verified before the next step?
Hold the rollout. Verify router metrics or access logs and wait for the agreed minimum sample; a zero-error result from two requests is not sufficient evidence to increase weight.
:::

```oca-lab
{
  "id": "cnpe-l-016-canary-sample-gate",
  "type": "branch",
  "title": "Make the next canary decision",
  "prompt": "Evaluate sample sufficiency and regional results before changing traffic weight.",
  "trademark": "Illustrative Kubernetes rollout administration exercise based on Kubernetes documentation. OpenCert Academy is independent of the Kubernetes project.",
  "start": "sample",
  "nodes": {
    "sample": {
      "prompt": "At five percent weight, the candidate receives two requests and zero errors, below the pre-agreed sample minimum. What should the operator do?",
      "choices": [
        {"label": "Increase the weight because the observed error count is zero.", "verdict": "avoid", "outcome": "The decision treats an insufficient sample as proof of health.", "explain": "Wait for the pre-agreed minimum sample and verify the router's measurements before advancing."},
        {"label": "Abort immediately without checking whether the traffic router sent candidate requests.", "verdict": "avoid", "outcome": "The action skips the measurement-path check.", "explain": "First verify candidate sample count in router metrics or access logs. Hold advancement while the sample is insufficient."},
        {"label": "Hold the rollout and verify candidate request counts in router metrics or access logs.", "verdict": "best", "outcome": "The next decision waits for sufficient evidence.", "explain": "A zero-error result from two requests is not enough to establish the candidate meets its threshold.", "next": "region"}
      ]
    },
    "region": {
      "prompt": "The sample reaches the minimum, but the candidate error ratio exceeds threshold in one region while the global metric is normal. What should happen?",
      "choices": [
        {"label": "Advance globally because the overall metric is within threshold.", "verdict": "avoid", "outcome": "The regional regression would be hidden by the aggregate.", "explain": "A failed regional signal is a reason to stop advancement even when the global view looks normal."},
        {"label": "Stop advancement, record region, weight, revision, window, sample and failure signature, then use the documented abort or stable-version path.", "verdict": "best", "outcome": "The candidate is contained and the evidence supports recovery.", "explain": "Record the failing slice and verify traffic returns to the stable version after the approved action."},
        {"label": "Raise the weight to see whether more traffic clears the regional error.", "verdict": "avoid", "outcome": "The rollout increases exposure while a threshold is failing.", "explain": "Do not increase candidate exposure after an agreed regional threshold fails."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using replica count as a precise traffic weight.** Request distribution can be uneven. Use a traffic router when precise splitting is a requirement.
- **Advancing before the metric window is representative.** Wait for an adequate sample and include the relevant regions or request classes.
- **Watching only cluster-wide averages.** Segment signals where a localized regression could harm users.
- **Treating missing metrics as a pass.** Define missing-data behavior and hold promotion when the signal cannot support a decision.
- **Confusing pause with rollback.** Pause progression for review; abort or roll back when the candidate must stop receiving traffic.
- **Ignoring dependencies and side effects.** Traffic control does not reverse database writes, emitted events, or incompatible schema changes.
:::

:::exam-lens Exam focus
- Explain how canary stages limit initial exposure and expand it after evaluation.
- Distinguish traffic weights from replica proportions and identify when a router is needed.
- Choose metrics and analysis windows that can support a promotion decision.
- Recognize the operational difference between pausing progression and aborting a rollout.
- Compare staged canary exposure with a blue-green preview and switch.
:::

## Summary

- A canary sends a subset of traffic to a candidate while the stable version remains available.
- Rollout steps should connect traffic changes to observation and explicit decisions.
- Metric quality, sample size, segmentation, and missing-data behavior affect the safety of automation.
- A pause holds progression; an abort or rollback restores the intended stable traffic path.
- Traffic management cannot reverse application side effects or make incompatible data changes safe.
