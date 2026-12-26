---
id: gcd-l-027
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-3.3
lang: en
title: Reduce incident impact with controlled traffic shifts
summary: Reduce incident impact with controlled traffic shifts. Apply the operational controls through evidence,
  bounded changes, and measured feedback.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/run/docs/rollouts-rollbacks-traffic-migration
  title: Rollbacks, gradual rollouts, and traffic migration
  checked: '2026-12-13'
  expect:
  - To roll out a new revision gradually
- url: https://docs.cloud.google.com/run/docs/about-instance-autoscaling
  title: About instance autoscaling in Cloud Run services
  checked: '2026-12-13'
  expect:
  - Cloud Run autoscaling adjusts the number of container instances
  - custom CPU and concurrency targets
  - maximum instances limit is a limit for each revision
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
A subscription platform deploys a new checkout revision before a large renewal window. Error reports increase in one region, but the prior revision remains healthy and the data schema is backward compatible. The incident commander needs to reduce exposure, protect remaining capacity, and decide whether a traffic shift or a full rollback is the safest next action.
:::

## What you need to know

### Contain impact before diagnosing everything
During an incident, the first goal is to limit user harm while preserving enough evidence to diagnose the cause. A deployment correlation is a strong lead, but not proof. Confirm the affected service, revision, region, request class, and user impact. Compare error rate and latency by revision, then check whether the prior version can safely serve current traffic. Avoid changing several variables at once, because that can hide the cause and create a second failure.

Traffic controls let an operator change exposure without immediately deleting a revision. Cloud Run supports directing traffic among revisions, including gradual rollout, traffic migration, and rollback. A small traffic percentage can test a candidate under real production conditions. The signal must be meaningful: a handful of requests cannot establish safety for a low-frequency failure. Define a minimum observation volume or time window and guardrails before the shift.

A canary is a controlled comparison. Route a limited share to the candidate while the stable revision continues serving most users. Monitor error ratio, latency percentiles, saturation, and business-specific outcomes such as completed checkout. Compare like-for-like request cohorts if traffic differs by region or customer type. A canary that looks healthy on aggregate may hide failure for one route or tenant.

### Traffic, capacity, and blast radius
A traffic split does not create unlimited capacity. Each serving revision may need its own instances, and revision-level maximums apply per revision. During a split, total instance count can exceed a per-revision maximum because multiple revisions serve traffic. Minimum capacity may also be apportioned across revisions. Check the effect on downstream connection pools and quotas before increasing the candidate share.

Traffic control is different from scaling. Scaling increases or decreases serving capacity within a revision. A traffic shift changes which revision receives requests. If the candidate is overloaded because its maximum is too low, adding candidate capacity may be appropriate. If the candidate has a correctness bug, sending more capacity to it increases harm. If both revisions are healthy but total demand exceeds supply, shift traffic to a region or service with proven headroom only when dependencies and data consistency allow it.

Use a clear incident threshold. For example, stop promotion if the candidate's server error ratio exceeds the stable revision by a defined margin over a sufficiently populated window, or if checkout completion drops. Thresholds should be tied to the service SLO and known baseline. Do not wait for a dashboard to become visually alarming. Alerts and the runbook should identify the exact revision and the action authorized at each severity.

### Comparison

| Action | Changes | Appropriate when | Main check |
|---|---|---|---|
| Reduce candidate traffic | Exposure to a revision | Candidate is suspect and stable version is healthy | Stable version compatibility |
| Add candidate capacity | Instances serving the candidate | Candidate is correct but under-provisioned | Dependency headroom and limits |
| Shift regional traffic | Location serving requests | One region is impaired and another is ready | Data, routing, and regional capacity |
| Roll back release | Deployed version through delivery workflow | Candidate causes harm and known-good release is safe | Schema and state compatibility |

## How it works in practice

The incident lead freezes further promotion and records the deployment identifier. The operator checks Cloud Run revision-level metrics and confirms the new revision has a higher error ratio while the prior revision remains within its normal range. The database schema change was additive, so the prior code can still read the current schema. The lead authorizes reducing candidate exposure, then the operator watches whether user errors fall and whether the stable revision has enough concurrency and instance headroom.

The team uses the Cloud Run console traffic controls or the documented gcloud traffic command for its deployment process. The important steps are to capture the current split, change only the affected service, and verify the resulting revision allocation. A safe change record includes the service, region, revisions, old and new percentages, operator, timestamp, and rollback trigger. If the stable revision begins saturating, the team must protect it with another action, such as temporarily reducing noncritical demand or increasing safe capacity.

For an illustrative progression, the team can move from a small candidate share to a larger one only after each observation gate passes. It should not use a fixed schedule alone. An automated promotion check should query suitable metrics and halt on missing data, increased errors, or insufficient traffic. A low request count is inconclusive, not a passing result. If the candidate fails a guardrail, restore traffic to the stable revision and keep the candidate available for investigation without serving ordinary production requests.

After containment, compare the candidate's logs, traces, and dependency calls with the stable revision. Determine whether the defect is in code, configuration, capacity, or an external dependency. If the candidate is correct but capacity-starved, tune its scaling configuration and repeat a controlled test. If behavior is defective, roll back through the normal delivery process. Maintain incident command ownership so one person coordinates changes and another verifies effects.



The operator should also preserve a before-and-after view of routing. Record the traffic percentages and revision identifiers before acting, then confirm the resulting configuration after the change. If an automated controller or a second operator can update traffic, coordinate ownership to avoid a race. A route change that is immediately overwritten creates confusion during the incident and may send more users to the suspect revision. The incident log should show each adjustment and its observed effect.

When the incident spans regions, compare regional health before moving traffic. A healthy application revision may still depend on a regional database, cache, or endpoint that is failing. Cross-region routing can increase latency or cause stale reads. The safest target is the one whose full request path is healthy, not merely the one with a green container health check. Set an expiry or review time for temporary routing changes so the emergency configuration is revisited after recovery.
:::warning Common pitfalls
- **Promoting by elapsed time alone.** Require healthy metrics and adequate sample size at each stage.
- **Treating a traffic split as capacity.** Verify instance and dependency headroom for every serving revision.
- **Changing traffic and configuration simultaneously.** Make one controlled adjustment and observe its effect.
- **Using aggregate metrics only.** Break results down by revision, route, region, and customer cohort where useful.
- **Deleting the candidate immediately.** Preserve evidence and keep it available for controlled diagnosis when safe.
:::

:::exam-lens Exam focus
- Choose a traffic action that limits exposure while preserving a healthy path.
- Distinguish a capacity problem from a correctness problem.
- Define evidence and guardrails for canary progression.
- Account for per-revision limits and downstream capacity during splits.
- Confirm compatibility before routing back to an older version.
:::

```oca-lab
{
  "id": "gcd-l-027-canary-branch",
  "type": "branch",
  "title": "Contain a failing canary",
  "prompt": "Choose the safest evidence-led operational response.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Across 2,100 requests, canary failures are 4.8% versus 0.4% on the prior revision, with database errors concentrated on the canary. What is the safest immediate step?",
      "choices": [
        {
          "label": "Shift traffic back toward the known-good revision while retaining the canary for investigation.",
          "next": "second",
          "verdict": "best",
          "outcome": "Customer exposure reduced",
          "explain": "The revision comparison and error class provide actionable evidence. Preserve logs and avoid deleting diagnostic context."
        },
        {
          "label": "Increase canary traffic to gather a larger sample before changing exposure.",
          "verdict": "avoid",
          "outcome": "Known failure amplified",
          "explain": "The existing sample and error gap are already material. More exposure raises user harm without being needed to justify containment."
        }
      ]
    },
    "second": {
      "prompt": "Traffic has shifted back. Which check establishes whether containment worked?",
      "choices": [
        {
          "label": "Close the incident because the traffic command returned success.",
          "verdict": "avoid",
          "outcome": "Control action mistaken for outcome",
          "explain": "Routing success does not prove requests recovered or that the canary stopped receiving traffic."
        },
        {
          "label": "Compare user-facing errors and latency by revision, confirm traffic share, and check database error volume.",
          "verdict": "best",
          "outcome": "Recovery measured",
          "explain": "A completed traffic command is not proof of recovery. Validate both routing state and the original symptom."
        }
      ]
    }
  }
}
```

:::predict A Cloud Run canary has 4.8% failed requests against 0.4% on the previous revision over 2,100 requests; database errors are concentrated on the canary, and the schema remains backward compatible. Should the incident commander move traffic back to the known-good revision?
Yes. The sample is meaningful, the failure gap is material, and the errors correlate with the canary while the prior revision can serve the compatible schema. Reduce canary traffic or roll back, then verify user-facing error and latency metrics recover. A regional network issue is a competing explanation, but the healthy previous revision and canary-specific database errors make rollback the lower-risk containment action. Preserve logs and revision details.
:::

## Summary

- Incident traffic changes should reduce harm and be easy to verify.
- A canary compares versions under controlled exposure.
- Scaling changes capacity; traffic shifting changes request distribution.
- Use revision-level signals and explicit thresholds to make the decision.
- Keep the known-good path viable and document each action.
