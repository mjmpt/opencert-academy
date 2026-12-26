---
exam: google-cloud-devops-pro
id: gcd-l-024
title: Operationalize Error Budgets and Burn-Rate Alerts
lang: en
level: Professional
objective_ids:
- gcd-3.1
summary: Turn user-facing SLIs and SLOs into actionable error-budget policies for release decisions and reliability
  work.
audience: Cloud engineers and SREs preparing for the Professional Cloud DevOps Engineer exam.
goal: Evaluate service objectives, budget consumption, and delivery risk using consistent measurement and explicit
  operating rules.
topics:
- gcd-3.1
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/stackdriver/docs/solutions/slo-monitoring
  title: Concepts in service monitoring
  checked: '2026-12-13'
  expect:
  - Request-based SLIs, where good service is measured by counting atomic units of service
  - Windows-based SLIs, where good service is measured by counting the number of time periods
  - rolling window-based compliance periods
- url: https://docs.cloud.google.com/stackdriver/docs/solutions/slo-monitoring/ui/create-slo
  title: Creating an SLO
  checked: '2026-12-13'
  expect:
  - A rolling window is a sliding period
  - compliance and remaining error budget are recomputed
- url: https://docs.cloud.google.com/stackdriver/docs/solutions/slo-monitoring/alerting-on-budget-burn-rate
  title: Alerting on your burn rate
  checked: '2026-12-13'
  expect:
  - monitor how quickly a service consumes the error budget
  - respond before an SLO is missed
status: draft
exam_version: Exam guide live November 23, 2026
---

:::brief Scenario
An online travel company has a booking service with high traffic during holiday campaigns. Its monthly availability target remains within bounds, but a recent deployment caused a short burst of failed reservations and consumed budget much faster than normal. The release manager needs a rule that responds to user impact early without treating every small fluctuation as a reason to stop all engineering work.
:::

## What you need to know

### Choose an indicator that fits the service decision
An SLI should represent a user-relevant property that the team can measure consistently. For a booking endpoint, a request-based availability SLI might count eligible requests that return a successful outcome. A latency SLI could count eligible requests under a stated threshold. A windows-based SLI can be suitable when the service requirement is expressed in intervals, such as a fraction of five-minute windows meeting a latency condition. The chosen method affects the meaning of the objective and error budget.

Define eligibility precisely. State which endpoint or user workflow is included, what counts as good, what is excluded, and where the measurement is taken. A load balancer metric may not represent completed user actions if application failures occur after the load balancer accepts a request. A synthetic check can cover a low-traffic workflow but may sample only a narrow path. Use a boundary that aligns with the user outcome and keep it stable enough to compare over time.

### Make objective and period operational
An SLO combines the SLI, the target, and a compliance period. The target needs a measurement method. “99.9% availability” is incomplete until the team identifies the event population, evaluation window, and treatment of retries or excluded traffic. Calendar periods and rolling windows lead to different operational views. A calendar month aligns with some reporting cycles and resets at a boundary. A rolling 30-day window continuously drops older observations and includes new ones, so its remaining budget changes as time passes.

An error budget is the tolerated bad portion implied by the SLO. For a request-based objective, if the target is 99.9% over 1,000,000 eligible requests, the nominal bad-event allowance is 0.1% of that population, or 1,000 requests. This arithmetic describes the objective, not a promise that failures will be evenly distributed. A short outage can spend budget quickly even when a period-level percentage still looks acceptable.

### Use burn rate as a decision signal
Burn rate expresses how quickly the service consumes its error budget relative to the pace allowed by the objective. A burn-rate alert can signal risk before the SLO is missed. The team should map alert conditions to actions that match impact and confidence. A rapid, sustained burn on a critical user workflow may pause risky feature deployments while responders mitigate the incident. A brief anomaly with no corroborating user impact may trigger investigation without a blanket release freeze.

An error-budget policy should be agreed before an incident. It can say which changes pause when budget is exhausted or consumption crosses an agreed threshold, who can approve an exception, and which work remains allowed. Security fixes, reliability work, and mitigations may need to continue during a feature freeze. Record the decision and review it after the incident. Do not silently relax the SLO to make a current dashboard appear healthy.

| Observation | Useful interpretation | Example response to define in advance |
|---|---|---|
| SLO is healthy and burn is ordinary | Current evidence supports normal release controls. | Continue the standard review and rollout process. |
| Fast burn alert, SLO not yet missed | The current failure pace can exhaust the remaining budget. | Investigate promptly and limit risky rollout exposure if user impact is confirmed. |
| Budget exhausted | The objective has no remaining allowance for the period under its measurement. | Apply the agreed feature-change policy and prioritize reliability work. |
| SLI data is missing or delayed | Compliance cannot be interpreted confidently. | Repair measurement and use a documented conservative operating decision. |

### Keep contractual and internal measures distinct
An SLA is an external commitment whose measurement rules and remedies come from the agreement. An SLO is an internal operating target. The internal objective can provide an early warning, but contractual reporting must use the contract's defined period and measurement. If the two use different request eligibility or windows, their numbers will differ. Preserve both definitions and avoid presenting one as the other.

SLOs also help focus engineering effort. If a team repeatedly spends budget on one user workflow, investigate the contributing change, dependency, capacity, or operational practice. The budget is a resource for balancing change and reliability, not a score for blaming an individual. A target that is too lax can hide user pain; one that is unnecessarily strict can block useful delivery without a user-centered reason. Revisit definitions when the product or traffic shape changes, and communicate the effect before altering a measurement.

## How it works in practice

A travel service measures successful booking requests at the application boundary. The team defines eligible traffic, excludes documented health checks, and records the exact success condition. It sets a rolling 30-day objective and reviews both compliance and budget remaining. An alert policy evaluates budget consumption so responders can act before a full-period miss. The on-call playbook distinguishes a confirmed fast burn from a telemetry gap.

For a concrete policy exercise, suppose the service targets 99.9% good requests in a 30-day period. A deployment begins at 14:00 UTC. At 14:12, a burn alert fires and traces show higher booking failure rates on the new version. The SLO has not yet failed. The incident lead should compare the affected version with the previous one, stop further rollout if the change is implicated, and restore service using the established rollback or traffic-shift procedure. The lead should not wait for the period to close merely because the aggregate objective remains compliant.

Before the next release, the team agrees on operating rules such as these:

1. A fast-burn alert pages the service owner and incident responder.
2. The responder checks user-facing symptoms and telemetry health before declaring an incident.
3. If a release correlates with the failures, halt expansion and use the known mitigation procedure.
4. Feature changes may be restricted under the team's budget policy, while remediation and reliability changes remain allowed.
5. The incident record includes the SLI evidence, deployment revision, decision, and follow-up owner.

The rules should name an owner and escalation path. A policy that says “stop releases when reliability is bad” leaves room for inconsistent responses. Specify which indicator and alert are used, what constitutes confirmation, and who can make an exception. Use monitoring history to tune alert sensitivity, while avoiding a target change that simply hides the observed failures.

After mitigation, review the impact and causes. Separate measurement defects from service defects. If requests were double-counted or health checks entered the denominator, correct the SLI definition transparently and recalculate only where the data supports it. If the indicator captured real failed bookings, preserve that result and address the cause. Record any SLO or window adjustment with an effective date so comparisons remain understandable. The purpose is to improve decisions, not to erase an uncomfortable period.

:::warning Common pitfalls
- **Choosing infrastructure health as a proxy for user success.** Measure the request or workflow outcome when that is what the objective promises.
- **Leaving the denominator vague.** Document eligible events, exclusions, and measurement boundary.
- **Confusing calendar and rolling periods.** Select the period that matches the decision and explain how budget changes over time.
- **Waiting for an SLO miss before acting.** Use burn-rate alerts as early warning under a defined response policy.
- **Freezing every change indiscriminately.** Define which feature changes pause and which reliability or mitigation work continues.
- **Changing the SLO during an incident to clear the dashboard.** Preserve evidence and review measurement changes separately.
:::

:::exam-lens Exam focus
- Select a request-based or windows-based SLI that matches a stated user outcome.
- Calculate the nominal error budget from a target and eligible-event count.
- Distinguish SLO compliance from burn-rate warning and from an SLA commitment.
- Choose an operational response when rapid budget consumption threatens reliability.
- Explain how calendar and rolling compliance periods affect interpretation.
:::

```oca-lab
{
  "id": "gcd-l-024-burn-branch",
  "type": "branch",
  "title": "Respond to booking budget burn",
  "prompt": "Choose the safest evidence-led operational response.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A 10-minute booking error window burns budget twelve times faster than sustainable, and the new revision owns most failures. What evidence should guide the first response?",
      "choices": [
        {
          "label": "Wait for the monthly SLO to cross its threshold before acting.",
          "verdict": "avoid",
          "outcome": "Early warning discarded",
          "explain": "Burn rate is intended to expose unsustainable consumption before the full window fails."
        },
        {
          "label": "Compare revision-level user SLIs and apply the predefined fast-burn containment policy.",
          "next": "second",
          "verdict": "best",
          "outcome": "User impact drives response",
          "explain": "The normalized burn and revision split connect the alert to customer impact. Preserve the window and sample context."
        }
      ]
    },
    "second": {
      "prompt": "The prior revision is healthy and can serve traffic. What should the release manager do?",
      "choices": [
        {
          "label": "Disable the burn alert because campaign traffic creates noisy totals.",
          "verdict": "avoid",
          "outcome": "Signal removed without diagnosis",
          "explain": "Normalize by the error budget and inspect request outcomes; disabling the alert removes early warning rather than resolving noise."
        },
        {
          "label": "Reduce or roll back the canary, then confirm errors and latency recover before resuming rollout.",
          "verdict": "best",
          "outcome": "Exposure reduced and verified",
          "explain": "Containment matches the evidence. A recovery check prevents relying on a control action that did not restore service."
        }
      ]
    }
  }
}
```

:::predict A booking service stays within its monthly error budget, but a 10-minute window after rollout consumes budget at twelve times the sustainable rate and reservation failures cluster on the new revision. Should the team wait for the monthly SLO to fail?
No. Burn rate expresses how quickly the budget is being consumed, so the short high-rate window is actionable before the monthly objective is breached. Compare revision-level user outcomes and use the defined fast-burn alert policy to contain the rollout. A traffic spike could explain more absolute errors, but the normalized budget burn and revision correlation resolve that uncertainty toward deployment impact. Keep the response proportional and preserve evidence.
:::

## Summary

- The SLI definition must identify good events, eligible events, and the measurement boundary.
- An SLO combines an indicator, target, and compliance period.
- Error budget quantifies tolerated bad events under the objective's definition.
- Burn rate can signal that budget is being consumed too quickly before an SLO miss.
- Predefined policy helps teams limit risky changes while continuing mitigation and reliability work.
- Keep internal objectives distinct from contractual SLA calculations.
