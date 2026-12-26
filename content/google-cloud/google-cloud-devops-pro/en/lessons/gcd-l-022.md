---
exam: google-cloud-devops-pro
id: gcd-l-022
title: SLIs, SLOs, SLAs, and Error Budgets
lang: en
level: Professional
objective_ids:
- gcd-3.1
summary: Define user-relevant SLIs and SLOs, distinguish SLAs, and use error budgets to guide delivery risk.
audience: Cloud engineers and SREs preparing for the Professional Cloud DevOps Engineer exam.
goal: Define user-relevant SLIs and SLOs, distinguish SLAs, and use error budgets to guide delivery risk.
topics:
- gcd-3.1
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/stackdriver/docs/solutions/slo-monitoring
  title: Concepts in service monitoring
  checked: '2026-12-13'
  expect:
  - 'Service-level indicator (SLI): a measurement of performance.'
  - An SLO is a target value for an SLI
- url: https://docs.cloud.google.com/stackdriver/docs/solutions/slo-monitoring/ui/create-slo
  title: Creating an SLO
  checked: '2026-12-13'
  expect:
  - The SLOs encapsulate your performance goals
  - rolling window
- url: https://docs.cloud.google.com/stackdriver/docs/solutions/slo-monitoring/alerting-on-budget-burn-rate
  title: Alerting on your burn rate
  checked: '2026-12-13'
  expect:
  - how quickly the error budget is consumed
  - before an SLO is missed
status: draft
exam_version: Exam guide live November 23, 2026
---

:::brief Scenario
A payroll platform has a 99.9% availability objective over a rolling 30-day window. An infrastructure change is scheduled after a month with higher failure rates, while the customer agreement permits a lower level of availability. Product leadership asks whether the team should ship the change, pause releases, or alter the objective. The SRE team must make the decision from a user-relevant indicator, a measurable objective, and the remaining error budget.
:::

## What you need to know

### SLI measures the service users receive
A service-level indicator is a measurement of one aspect of service performance. Availability can be measured as successful eligible requests divided by all eligible requests. Latency can be measured as requests below a threshold divided by eligible requests. The numerator, denominator, exclusions, and measurement boundary matter. Counting only healthy server processes can miss failed user requests. Excluding a request class without documenting the reason can make the indicator misleading.

Choose an SLI that correlates with user experience and can be measured consistently. A request-based SLI counts good and total events across a period. A windows-based SLI counts intervals that meet a defined condition. A request-based availability measure is useful when traffic volume varies widely because each eligible request contributes to the ratio. A windows-based measure can fit systems where the requirement concerns time intervals, such as latency remaining below a threshold during a percentage of five-minute windows. State the method so a dashboard and an incident review use the same definition.

### SLO sets a target and a compliance period
A service-level objective is a target for an SLI over a period. For example, “at least 99.9% of eligible checkout requests succeed over a rolling 30-day period” combines an indicator, a goal, and a compliance period. The period is not decorative. Calendar windows reset at a boundary; rolling windows continuously include the most recent interval and drop older data as time advances. Choose a period that matches the service decision.

An SLO should be meaningful to users and operationally attainable. A target of 100% leaves no error budget. Raising a target from 99% to 99.9% can materially reduce allowed failures without changing user-visible needs. Teams should use evidence about user expectations, service history, and commitments rather than selecting the most impressive number. Cloud Monitoring supports service SLOs and lets teams review compliance and budget measures.

### SLA is a commitment with consequences
A service-level agreement is a commitment made to customers, often with remedies when the commitment is missed. Its scope and measurement rules come from the contract. An internal SLO is an operational target that helps the team manage reliability. A service-level indicator is the measurement used to evaluate a target. These terms are related but not interchangeable. An internal SLO is commonly tighter than a public or contractual commitment, giving the team warning before a contractual breach. Do not treat an internal dashboard as proof of contractual compliance unless its measurement matches the agreement.

### Error budget connects reliability and change
For a request-based SLO, the allowed bad events are the eligible events multiplied by one minus the SLO goal. At a 99.9% goal over 1,000,000 eligible requests, the nominal error budget is 1,000 bad requests. The observed consumption depends on the SLI definition and compliance window. An error budget is not a separate pool of time that can be spent regardless of service traffic. It is a quantitative way to reason about how much unreliability remains while still meeting the goal.

A budget near zero signals that risky changes could cause an SLO miss. It does not automatically prescribe a universal freeze. The team should define a policy that links budget state or burn rate to actions, such as pausing feature releases, prioritizing reliability work, or allowing only mitigations. The policy should name who decides, which deployments are exempt, how emergency fixes proceed, and how the decision is revisited. A fast burn rate may warrant an alert before the total budget is exhausted.

| Term | Operational meaning | Typical decision |
|---|---|---|
| SLI | Measured service outcome | Are users receiving successful, timely responses? |
| SLO | Target and time window for the SLI | Is reliability meeting the team’s goal? |
| Error budget | Failure allowance implied by the SLO | How much risk remains for changes in this window? |
| SLA | External or contractual commitment | Has the provider or service met its agreed obligation? |

## How it works in practice
The payroll team defines its request-based availability SLI as successful responses divided by eligible requests. It excludes health-check traffic because those calls do not represent payroll actions, and it documents treatment of client errors so that denominator changes do not hide server failures. The monitoring service records the chosen metric and the service team uses the same filter in its dashboard, alerts, and weekly review.

For a 99.9% rolling 30-day objective, the team estimates the request budget from actual eligible traffic. If there were 2,400,000 requests in the period, the 0.1% allowance is 2,400 bad requests. If 2,100 have already failed, 300 remain under the simple request-count interpretation. This does not mean the service is safe for any 300 additional failures: a sudden cluster of errors can signal an ongoing incident, and the rolling window continues to change as traffic and old events move through it.

The team creates an SLO in Cloud Monitoring using the service’s availability metric, a 99.9% goal, and a rolling period. It configures an SLO burn-rate alert so rapid consumption wakes the on-call engineer. It also displays remaining budget in the release dashboard. The budget policy says that ordinary feature releases pause if the remaining budget falls below the agreed threshold or a fast-burn alert fires. Incident fixes and mitigations remain eligible, but they still use normal review and rollback controls.

Before the scheduled infrastructure change, the change owner checks current SLO compliance, remaining budget, recent burn rate, and the failure trend. The latest failures trace to a dependency timeout. The planned change alters connection pooling, so the owner proposes a limited canary with a small traffic share and a rollback threshold tied to the same availability and latency indicators. The SRE reviews whether the canary can worsen the known failure mode. If the budget is nearly exhausted and evidence is weak, the team defers the risky rollout and uses the window for testing or reliability work. If the change is a direct mitigation, the team can proceed with tighter observation and a tested rollback.

The business SLA is checked separately. It promises a monthly service level under its own definitions. The internal rolling SLO can warn the team sooner, but its reporting period and exclusions may differ. The account team should use contract-defined calculations for customer remedies. The SRE team should retain a mapping between the contract measure and the operational SLI, noting where they differ. That prevents two dashboards with similar labels from making conflicting claims.

Record the SLI, objective, period, remaining budget, burn rate, change decision, and follow-up owner. Repeated misses call for investigation and system improvement. Lowering the target to make reports green does not improve reliability.

:::warning Common pitfalls
- **Using an infrastructure metric as a proxy for user success.** Validate that the SLI tracks an outcome users notice.
- **Changing the denominator during an incident.** Keep eligible-event rules stable and explain any approved change.
- **Confusing an SLO with an SLA.** Read the contract for external commitments and use the SLO to manage operations.
- **Treating budget as a fixed number of minutes.** Calculate it from the SLI, goal, traffic, and compliance period.
- **Freezing every change at low budget.** Define a risk policy that distinguishes feature work from reliability mitigation.
- **Setting 100% as a target.** A 100% SLO leaves no error budget and can make rational change decisions impossible.
:::

:::exam-lens Exam focus
- Select request-based or windows-based SLI methods that fit the user requirement.
- Identify the SLI, target, and compliance period that define an SLO.
- Calculate the simple error budget from eligible events and the target percentage.
- Distinguish internal reliability objectives from external contractual commitments.
- Apply budget and burn-rate signals to change decisions, including mitigation and rollback.
:::

```oca-lab
{
  "id": "gcd-l-022-budget-branch",
  "type": "branch",
  "title": "Protect payroll reliability",
  "prompt": "Choose the safest evidence-led operational response.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The payroll SLI meets its 30-day target, but recent request failures are concentrated during submissions. What should the SRE do before approving the infrastructure change?",
      "choices": [
        {
          "label": "Inspect the SLI definition and recent request-level failures, then hold the change while assessing current budget burn.",
          "next": "second",
          "verdict": "best",
          "outcome": "Current impact assessed",
          "explain": "The aggregate window can hide a fresh cluster. Verify denominator, user workflow, and burn before adding change risk."
        },
        {
          "label": "Proceed because the rolling monthly number remains above target.",
          "verdict": "avoid",
          "outcome": "Recent failures ignored",
          "explain": "A passing aggregate does not establish current health. The submission path is already showing user impact."
        }
      ]
    },
    "second": {
      "prompt": "The request SLI confirms a fast burn and the candidate change is not required for recovery. What is the next action?",
      "choices": [
        {
          "label": "Defer the change, restore stable service, and resume only after the agreed indicator and budget policy support it.",
          "verdict": "best",
          "outcome": "Change risk contained",
          "explain": "This protects users while leaving the objective and measurement intact. Reassess after recovery with the service owner."
        },
        {
          "label": "Redefine eligible requests to exclude the failing submission path.",
          "verdict": "avoid",
          "outcome": "Measurement loses user meaning",
          "explain": "Changing the denominator to hide failures corrupts the indicator and does not restore payroll submissions."
        }
      ]
    }
  }
}
```

:::predict The payroll availability SLI is 99.94% for the rolling window, yet the last 40 minutes show 18% failed employee submissions while health checks remain green. Should the team treat the month’s SLI as proof that the scheduled change is safe?
No. The SLI is aggregated over a longer window and may conceal a concentrated current failure. Validate the request-based indicator, its eligible-request denominator, and the affected workflow before deciding. Green process checks are a competing but weaker signal because they do not establish successful user submissions. Pause the risky change while investigating the recent burn and restore service reliability.
:::

## Summary

- An SLI measures an aspect of service performance that matters to users.
- An SLO applies a target to that indicator over a defined compliance period.
- An SLA is a contractual commitment with its own scope and consequences.
- Error budget quantifies allowed bad events and supports explicit release policy.
- Burn-rate alerts can identify rapid reliability loss before the budget is fully consumed.
- Use the objective to guide change risk, not to disguise recurring reliability problems.
