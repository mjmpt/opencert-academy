---
id: gcd-l-018
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-2.2
lang: en
title: Choose rollout stages and telemetry gates
summary: Choose rollout stages and telemetry gates.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/deploy/docs/deployment-strategies/canary
  title: Use a canary deployment strategy (Google Cloud)
  checked: '2026-12-13'
  expect:
  - deploy analysis
  - metrics from Google Cloud Observability
- url: https://docs.cloud.google.com/deploy/docs/deployment-strategies/manage-rollout
  title: Manage rollouts (Google Cloud)
  checked: '2026-12-13'
  expect:
  - canary-25
  - there's no old version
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
A media platform is replacing a recommendation service used by several customer applications. The new build passes integration tests, but a full production switch could affect every region at once. The on-call team needs a rollout plan that advances only when staged traffic and service signals support the next step.
:::

## What you need to know

### Match rollout shape to failure impact
A rollout strategy controls how a new version reaches a target and how much exposure occurs before completion. A standard deployment can be appropriate for a low-risk change with strong validation and a rapid recovery path. A canary introduces a new version to a portion of traffic before wider exposure. A phased rollout limits the blast radius and creates decision points, but it does not make a defective release safe by itself.

Cloud Deploy can run canary phases such as `canary-25`, `canary-50`, and `stable`. With verification enabled, a verify job can run in each phase. On a first deployment to a target, there may be no existing version with which to split traffic, so Cloud Deploy skips canary phases and proceeds to stable. This matters when teams assume a first rollout will exercise the same staged path as later releases.

Pick stages based on traffic shape, system capacity, and time to detect harm. A 5% canary may be too small to reveal a failure that affects one region or customer segment. A larger canary increases signal but also increases exposure. Ensure the sampled traffic resembles the real population. If a canary receives only internal traffic, it may not expose customer-specific configuration or regional dependency behavior.

### Use measurements that can stop or advance a phase
Before release, define the success measures, evaluation window, minimum request count, and action for each outcome. Useful signals often include request failures, latency, resource saturation, and domain-specific outcomes. For recommendations, the team might track service errors and a quality proxy that is safe to measure online. Avoid choosing a metric simply because it is easy to chart.

Cloud Deploy deploy analysis can use metrics from Google Cloud Observability or another supported metrics provider to inform whether to advance a canary. Analysis should be repeatable and tied to a phase. A human review can still be appropriate for high-impact systems, but it should use the same named evidence and record the reason for proceeding. Do not let an alert threshold silently become an automatic promotion rule unless the query and failure handling have been reviewed.

Set thresholds from an existing service objective and known baseline. A threshold that is stricter than normal variation will block healthy releases; one that is too loose can approve damaging behavior. For low-volume services, evaluate counts and longer windows. For high-volume services, shorter windows may provide enough evidence, but account for delayed effects such as queue buildup or cache churn.

### Recovery is part of the strategy
A canary is useful only if the team can stop exposure and recover. Confirm that the prior version is still deployable, the database change remains compatible, and traffic can be routed back. A rollback of application code may not reverse an irreversible data migration. Use expand-and-contract changes when schema compatibility is required: introduce a backward-compatible field or path, deploy consumers, then remove the old structure in a later change.

Write down who can pause or abort a rollout and how the team will communicate. If automatic analysis fails, decide whether the default is to halt, retry, or require human judgment. A missing metric should not be interpreted as a healthy metric. Distinguish “no data” from “zero errors.” Likewise, a successful verification container does not guarantee every customer workflow works; pair it with service-level telemetry.

| Strategy or signal | Useful when | Main limitation |
|---|---|---|
| Standard rollout | Low risk and simple recovery | Broad exposure can happen quickly |
| Canary phases | Traffic can be split and signals are timely | Small samples can hide segment-specific faults |
| Verification task | A repeatable functional check is available | Coverage is limited to the configured test |
| Metric analysis | Service behavior can be measured by phase | Bad queries or missing data can mislead |

## How it works in practice

For the recommendation service, the release owner defines phase gates before deployment. At each phase, verify the expected revision, run a synthetic request, and compare production error ratio and latency to the baseline. The deployment analysis should query the canary’s metric labels, not the entire service if old and new traffic are mixed. If the metric system cannot separate versions, use a supported label or a verification job that targets the new revision.

A decision table helps the on-call team respond consistently:

| Result | Decision |
|---|---|
| Checks pass and minimum traffic reached | Advance to the next configured phase |
| Error or latency threshold is breached | Halt rollout and investigate or recover |
| Metric query returns no samples | Treat as inconclusive, do not advance automatically |
| Verification task fails | Keep the rollout from promotion and inspect task logs |

Cloud Deploy’s rollout view records phases and jobs, including verification jobs when configured. Inspect the active phase and job result before changing traffic. If a rollout fails, use the documented retry or abort path for the rollout rather than starting an unrelated deployment that obscures the evidence. A subsequent recovery release should reference the known-good artifact and use the same target controls.

### Review the signals after completion
After the final phase, continue observing service indicators for the expected stabilization period. Some problems appear only under peak load or after background work catches up. Confirm that alerts remain active and that the deployment marker appears in the dashboard. Close the change only after the release owner records the final decision and any follow-up work.

For an audit, preserve the thresholds and metric query used at the time of rollout. A later dashboard adjustment can change how a historical period appears. Store the query text, monitoring link, rollout identifier, and relevant logs in a durable change record with access controls. This makes the decision reproducible while limiting unnecessary exposure of customer data.

### Handle first-time deployments carefully
A canary strategy depends on an old version that can share traffic. When no old version is running, a target’s first deployment may go straight to stable. Plan a separate validation path for that event, such as a pre-production target or a restricted initial traffic route. Do not claim that a canary protected a first deployment if no traffic split occurred.

A sensible rollout design also considers regional diversity. If the product operates in multiple regions, one region may act as an early stage only when it represents the dependencies and traffic patterns of later regions. A region with different data residency, network path, or customer mix may not be a valid proxy. Document the assumptions and monitor each expansion.

:::warning Common pitfalls
- **Using a tiny canary without enough requests.** Define a minimum sample requirement and mark sparse data inconclusive.
- **Advancing because a dashboard is empty.** Treat missing samples as unknown, not as zero failures.
- **Assuming the first deployment includes canary phases.** Confirm whether an existing version is available for traffic splitting.
- **Ignoring database compatibility.** Make schema changes safe across both old and new application versions.
- **Stopping measurement at 100% traffic.** Watch for delayed effects during a defined stabilization period.
:::

:::exam-lens Exam focus
- Select a staged strategy that reduces blast radius while producing meaningful evidence.
- Explain how canary phases and verification jobs relate in Cloud Deploy.
- Use telemetry thresholds and minimum samples to decide whether to advance.
- Recognize that rollback depends on compatibility and a recoverable prior version.
:::

### Canary gate review

A team proposes promotion after ten minutes if CPU remains below 70 percent. The new revision receives half as many requests as the stable revision. CPU may pass while latency or errors worsen. The team adds customer-facing success and latency measures, keeps CPU as diagnostic evidence, and requires representative volume. A possible explanation for higher latency is a different request mix. Comparing request classes shows similar traffic, and the latency regression persists, supporting a change-related issue. A canary limits exposure; it does not make weak metrics meaningful. Define metric source, evaluation interval, minimum sample, threshold, and action for missing data before rollout. The gate should pause when required telemetry is absent. Include an owner who can interpret results and a recovery plan. Metrics from Google Cloud Observability should be scoped to the delivery pipeline and target under review. Watch for delayed data, smoothing windows, and unrelated traffic. A named 25 percent stage describes a rollout step, not statistical confidence. Record stage timing and decision. If analysis pauses, check data quality and rollout state before manually advancing. A forced promotion needs an owner and rationale. For an initial deployment there is no old version for direct comparison, so establish a suitable baseline rather than inventing a control.

:::predict At a 25 percent canary, CPU passes but latency is higher than the stable revision under comparable volume and request mix. Should promotion continue?
Pause promotion. The customer-facing regression is direct negative evidence; passing a CPU-only threshold does not establish acceptable service behavior.
:::

## Summary

- Canary stages limit exposure and provide decision points when traffic can be split.
- Verification can run in each phase, while metric analysis can inform progression.
- A first deployment may skip canary phases because no prior version exists.
- Define thresholds, sample requirements, and failure actions before deployment.
- Keep recovery, migration compatibility, and post-rollout monitoring in the plan.
