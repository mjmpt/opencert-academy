---
id: cgoa-l-021
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-patterns-2
lang: en
title: Progressive delivery with canary and blue-green patterns
summary: Choose staged exposure and promotion controls that limit the impact of a release.
origin: ai-draft
sources:
- url: https://fluxcd.io/flagger/usage/deployment-strategies/
  title: Deployment Strategies (Flagger, Flux)
  checked: '2026-12-13'
  expect:
  - Canary Release (progressive traffic shifting)
  - stepWeight
  - Blue/Green (traffic switching)
  - live traffic will be switched from the old version to the new one
- url: https://fluxcd.io/flagger/usage/metrics/
  title: Metrics Analysis (Flagger, Flux)
  checked: '2026-12-13'
  expect:
  - service level objectives (SLOs)
  - HTTP request success rate and duration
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
A regional credit union is replacing the statement service before a monthly billing run. The current version is stable, but the new build changes database access and must be observed under representative traffic. The platform team needs a release pattern that exposes the build gradually, defines who may promote it, and gives operators a clear abort path if service indicators worsen.
:::

## What you need to know

### Progressive delivery is a control loop around exposure

Progressive delivery changes how a candidate reaches users. Instead of making the new version the only serving version at once, an operator defines stages, evidence, and promotion decisions. This is a deployment pattern, not a guarantee of application correctness. It lowers the number of users affected while uncertainty remains, provided traffic routing, health signals, and operational response work as designed.

The desired release sequence belongs in declarative configuration. A controller observes that configuration and the running rollout, then performs the next permitted action. Reviewers can inspect the policy change before it affects production. The team should still define who can alter the policy and how a rollback or abort is requested. A deployment controller cannot infer that a particular error rate is acceptable unless the organization supplies a usable analysis or human decision process.

### Canary: increase exposure in measured steps

A canary sends a small share of production traffic to a candidate while the stable version continues serving the rest. The rollout can describe weights and pauses. A pause can provide time for metric analysis or human review. With a traffic router, the configured weight can influence request routing directly. Without traffic management, a controller may approximate a percentage by changing replica counts, so the achieved user share can be coarse, especially with few replicas.

A canary suits releases where the team wants to compare live behavior while keeping a stable service available. It is useful when the application can run old and new replicas concurrently and when the team can attribute observations to each version. The operator should plan how sessions, caches, schema changes, and background jobs behave across both versions. If the candidate writes data that the old version cannot read, traffic weighting alone does not make the change safe.

A measured progression might use 5 percent, then 20 percent, then full traffic, with analysis or a pause between stages. Those numbers are illustrative policy choices, not universal safe defaults. A meaningful gate should combine service-level signals with an adequate observation window. A short interval can miss periodic workloads. A metric threshold should have a named owner and a response procedure.

### Blue-green: switch between two environments

Blue-green maintains an active environment and a preview environment. The candidate is deployed to preview and checked before the active service is switched. The operator can inspect the candidate through a preview route or run automated validation against it. Promotion changes which environment receives production traffic. The former active environment may remain available briefly as a rollback target, subject to data compatibility and the controller's cleanup policy.

This pattern makes the traffic switch easy to reason about: production points to one environment, then moves to the other. It can provide a rapid application-level rollback when the previous environment remains viable. It may require capacity for both versions, and it does not reverse database writes or external side effects. Teams should explicitly test readiness and consider whether background consumers run in both environments. If both versions process the same queue, duplicate work may result unless the design prevents it.

Some controllers support automatic promotion after a configured delay, while others can wait for an explicit promotion. Automatic promotion reduces routine operator work but requires confidence in the checks that precede it. Manual promotion adds a human checkpoint and can delay delivery. The choice should reflect impact, evidence quality, and the response coverage available during the release window.

### Separate deployment from release

Deployment places a candidate where it can run. Release exposes its behavior to users. These actions can happen together, but progressive patterns intentionally separate them. A canary controls exposure by traffic share over stages. Blue-green controls exposure through an active/preview switch. Feature flags can independently limit a code path inside an application, but a flag is not a substitute for infrastructure health checks or artifact validation.

| Pattern | Exposure mechanism | Useful when | Operational concern |
|---|---|---|---|
| Canary | Gradually adjust traffic share | Compare live behavior in stages | Small replica counts may make weight coarse without a router |
| Blue-green | Switch active service from one environment to another | Validate a full candidate before a clear cutover | Requires capacity and compatible data behavior |
| Rolling deployment | Replace instances in batches | Routine updates with compatible versions | Old and new instances coexist during transition |
| Feature flag | Enable a code path for selected users | Decouple code deployment from feature availability | Flag lifecycle and server-side behavior need governance |

## How it works in practice

For the credit union, the team first confirms that both application versions can use the current schema. It defines a canary sequence and chooses signals such as request failure rate, latency, and statement-generation completion. It then verifies the traffic provider and alert routing in a lower environment. The specific rollout syntax varies by controller and routing integration, so reviewers should validate it against the deployed controller version.

A simplified Argo Rollouts strategy can express staged traffic and observation pauses:

```yaml
strategy:
  canary:
    steps:
    - stepWeight: 5
    - pause: { duration: 10m }
    - stepWeight: 20
    - pause: { duration: 20m }
    - stepWeight: 100
```

This excerpt conveys sequencing only. It does not configure metric analysis, service routing, an alert, or rollback policy. The team adds those separately and checks that the controller's traffic integration actually receives the weights. For low-volume services, a percentage sample may contain too few requests to support a sound conclusion. Operators can extend observation, use synthetic transactions, or keep the release manual until enough evidence exists.

During the change window, the on-call engineer checks that the stable and candidate versions are healthy, confirms the first stage has reached its intended exposure, and watches the selected indicators. If a threshold is crossed, the runbook names the action: abort or pause the rollout, capture the relevant evidence, and notify the service owner. A successful controller status means the configured rollout reached its desired step. It does not establish that the business process completed correctly, so the team also checks a representative statement workflow.

If a blue-green switch is selected instead, the team deploys the candidate to preview, runs compatibility checks, and confirms the preview endpoint does not expose customer data. It then promotes the candidate by changing active service selection. After promotion it retains the previous environment only as long as capacity and data safety permit. A rollback plan must identify whether the old application can safely operate against data written by the new one.

:::predict During a statement-service canary, candidate HTTP success and duration are worse than stable. The controller reports its traffic step completed, the statement dashboard is delayed, and the database team reports no saturation. A release manager proposes promotion because the controller is green. What should the on-call engineer conclude and verify?
The completed step means the controller executed the exposure action, not that the candidate met its release objective. Worse request success and duration are adverse signals; delayed business data leaves an important outcome unknown. No database saturation weakens one explanation but does not clear the candidate. Pause or abort under the agreed gate, preserve stable routing, and compare version-attributed measurements over the same window. Verify source, sample size, and attribution. Do not promote until service and business checks meet approved criteria. Assess candidate writes separately before calling rollback complete.
:::

```oca-lab
{
  "id": "gitops-cgoa-021-release-branch",
  "type": "branch",
  "title": "Decide whether a canary is ready to advance",
  "prompt": "Use version-attributed service signals and business evidence to decide promotion.",
  "start": "signals",
  "nodes": {
    "signals": {
      "prompt": "Candidate HTTP success is 97.8 percent versus stable 99.6 percent; candidate p95 is 840 ms versus stable 510 ms. Statement completion data is delayed. Database saturation is absent. Controller says the traffic step completed. Decide.",
      "choices": [
        {
          "label": "Promote because database saturation is absent and controller reports success.",
          "verdict": "avoid",
          "outcome": "Release advances despite adverse signals and missing evidence.",
          "explain": "A green controller status is not a quality gate. Worse success and latency plus delayed business data require a hold."
        },
        {
          "label": "Pause or abort under the agreed gate, preserve stable traffic, verify attribution and time window, and retrieve statement evidence before promotion.",
          "next": "recovery",
          "verdict": "best",
          "outcome": "Exposure is held while adverse and missing evidence is resolved.",
          "explain": "Controller completion confirms the step, not service success. Both candidate indicators are worse and business outcome is unknown."
        }
      ]
    },
    "recovery": {
      "prompt": "Metrics are correctly attributed and sustained across the approved window. Statement completion is also below baseline for candidate requests. What next?",
      "choices": [
        {
          "label": "Switch to blue-green and remove candidate from observation without checking writes or side effects.",
          "verdict": "avoid",
          "outcome": "A pattern change is mistaken for recovery evidence.",
          "explain": "Blue-green changes traffic mechanics. It does not repair behavior or reverse data effects. Contain exposure and assess writes."
        },
        {
          "label": "Keep candidate paused or route it back to zero, capture version-specific evidence, notify release owner, and investigate before a reviewed promotion attempt.",
          "verdict": "best",
          "outcome": "Release stops on corroborated customer-impact evidence.",
          "explain": "Independent service and business signals support a candidate regression. Follow abort path and require a corrected candidate with renewed checks."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a weight as an exact user percentage.** Replica-based approximation can be coarse. Use supported traffic routing when precise splitting matters.
- **Promoting on a single short health check.** Select signals and an observation period that cover meaningful workload behavior.
- **Assuming rollback reverses data changes.** Plan schema compatibility and external side effects independently.
- **Running duplicate background consumers.** Decide whether both versions may process jobs during overlap.
- **Using automatic promotion without a reliable gate.** Test analysis and alert paths, or require a human checkpoint.
- **Calling a completed rollout a successful service release.** Verify business outcomes after the controller reports completion.
:::

:::exam-lens Exam focus
- Choose a canary when exposure should rise in stages while a stable version remains available.
- Choose blue-green when a separately validated candidate and a clear traffic switch fit the capacity and data constraints.
- Distinguish application deployment from user release and recognize feature flags as a separate control.
- Identify traffic routing, health evidence, and rollback limitations as part of the pattern design.
:::

## Summary

- Progressive delivery controls exposure while a candidate is evaluated.
- Canary stages traffic and can pause between configured weights.
- Blue-green validates a preview environment before switching active traffic.
- Controller success does not prove application or business correctness.
- Data compatibility and side effects determine whether rollback is safe.
