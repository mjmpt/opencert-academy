---
id: prom-l-008
exam: pca-prom
exam_version: Current PCA outline on Linux Foundation certification page, checked 2026-12-13. Version number not
  stated.
objective_ids:
- pca-prom-observability-slo-sla-sli
lang: en
title: Turning service expectations into measurable objectives
summary: Distinguish SLIs, SLOs, and SLAs, then connect a user-facing reliability target to measured service behavior.
origin: ai-draft
sources:
- url: https://sre.google/sre-book/service-level-objectives/
  title: Service Level Objectives (Google SRE book)
  checked: '2026-12-13'
  expect:
  - service level indicator
  - target value or range
- url: https://prometheus.io/docs/practices/alerting/
  title: Alerting practices (Prometheus)
  checked: '2026-12-13'
  expect:
  - alert on symptoms
  - user-visible errors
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
A payroll provider receives tickets that its reporting API feels unreliable, but the infrastructure team’s CPU graphs look normal. The service owner needs a shared way to describe reliability, measure whether users receive a usable response, and decide when the team must investigate. The service also has a customer contract with a response process, so engineers must keep the internal engineering target distinct from the external commitment.
:::

## What you need to know

### The three terms answer different questions

A service level indicator, or SLI, is a quantitative measure of some aspect of the service delivered to users. Common examples include successful-request fraction, latency, throughput, and availability. An SLI needs a precise definition. “Fast” is not measurable until the team defines which requests count, where timing begins and ends, how failures are handled, and over what window results are aggregated. A metric name by itself does not define a useful SLI.

A service level objective, or SLO, is a target or range for an SLI. For example, the team might require that at least 99.9% of eligible report requests succeed over a rolling 30-day window. That statement combines a chosen indicator, a threshold, a population, and a measurement period. The target should reflect user needs and business tradeoffs. It is not automatically a guarantee that every request succeeds or a claim that the system can never fail.

A service level agreement, or SLA, is an external commitment that commonly specifies consequences or remedies if an agreed service level is not met. Contract language varies, so read the actual agreement. An internal SLO can be stricter than the SLA to give operators warning before the organization breaches a customer commitment. The terms are related, but substituting one for another confuses measurement, engineering goals, and contractual obligations.

### Define the measurement boundary

For request success, the team must decide what counts as an eligible request and what counts as a good outcome. If a browser-facing API returns a successful status while the report body is incomplete, a status-only indicator may overstate user success. If measurement begins only after a request reaches the application, it may miss a failure at a gateway or client network. Select a boundary that corresponds to the user experience, then document where the measurement is collected and what it cannot observe.

Latency indicators need similar care. Averages can hide slow requests that affect a small but important group. A percentile or a fraction of requests under a threshold may better express the objective, depending on the service’s behavior and available measurements. Low-volume services can produce unstable estimates, while mixed request types can hide a slow operation behind high-volume fast traffic. Segment only when the distinction matters operationally and the dimensions remain bounded.

An availability indicator should state its denominator. One approach is the fraction of valid requests that receive a usable response. Another is time-based availability. These can tell different stories: a short outage during a quiet period may affect few requests but still count as unavailable time. Choose the model that matches the service and explain exclusions. Do not remove failed requests from the denominator simply because the service was overloaded. That would make the indicator look better precisely when users are hurt.

### Error budgets and operational choices

An SLO below 100% implies an allowed amount of failure over its measurement window. For a request-based objective, the error budget is the fraction of eligible requests that may fail while the target remains satisfied. For a 99.9% success target, the budget is 0.1% of the eligible requests in that window. Teams can use the remaining budget to guide release risk and reliability work. The budget does not make failures harmless. It makes the chosen tradeoff visible and gives teams a common decision rule.

A rolling window provides a recent view, while a calendar window can align with business reporting. A fast burn rate may justify an urgent response before the full window violates the objective. Alert rules should focus on user symptoms and leave room for small transient blips.

### Put metrics and alerts in their correct roles

Prometheus stores time series; it does not decide the organization’s contract or choose a defensible SLO for a product. Instrumentation and PromQL can calculate the numerator and denominator for a request SLI. Recording rules can make a repeated calculation easier to reuse. Alerting rules can notify responders when a symptom or budget consumption warrants action. A dashboard can show the objective’s current measurement, trend, and relevant breakdowns. Each is a tool supporting the policy decision, not a substitute for defining that policy with service owners.

| Term | Main question | Example |
|---|---|---|
| SLI | What measurable service behavior do users receive? | Share of valid report requests completed successfully |
| SLO | What target do operators aim to meet? | At least 99.9% success over a stated window |
| SLA | What external commitment and consequence apply? | Contractual availability threshold with a defined remedy |

## How it works in practice

The payroll provider reviews tickets and finds that users care about completed reports, not the health of a particular server. The team defines a good event as a valid report request that returns a complete response within two seconds. It defines the total eligible population as valid requests to the production reporting API, excluding requests rejected as malformed before processing.

For an illustrative month with 2,000,000 eligible requests, a 99.9% success objective permits 2,000 failed requests within the window. If 1,600 fail, the service has consumed 80% of that period’s request-based budget. That calculation alone does not determine whether to page. Operators consider the rate of budget consumption, current user impact, and the agreed response policy. A sudden wave of failures may need immediate action; a small isolated issue may be tracked without waking the team.

The team instruments request outcomes at the API boundary and validates the data against sampled traces and support cases. It checks that retries do not inflate success and that malformed input is excluded only as documented. A dashboard presents the objective, measurement window, recent success fraction, and an error breakdown. The dashboard links to diagnostic panels, while the alert is based on a sustained user-facing symptom or a rapid burn of the remaining budget.

Next, the owner compares the internal target with the signed SLA. The agreement uses a different measurement window and has exclusions defined by contract. The owner asks the legal and support teams to confirm that the operational metric is aligned with the actual commitment. The engineering SLO remains a planning target, and the SLA remains the external promise. If the SLO is missed but the SLA is not, the team still investigates because the internal target exists to surface risk earlier. If the SLA is breached, customer communications follow the contract process rather than an improvised interpretation of a dashboard.

Finally, the team reviews whether the indicator leads to useful action. If an alert fires when one backend shard slows but the overall API remains within its target, the alert may be too low in the stack. If a low-volume report class is obscured by a large fast class, the team may define a separate indicator for that request class. Each refinement is documented with its population and rationale so that historical comparisons remain interpretable.

:::predict At 10:05 the checkout SLI shows 96.8% successful requests over the agreed 30-day window, while the SLO target is 99.9%. The alert page also shows a brief five-minute drop to 92%, followed by recovery. A manager asks whether the service is currently failing and whether the monthly objective is still met. Which evidence should drive the answer?
The five-minute dip describes a short interval, while the SLI and SLO comparison uses the stated 30-day window. At 96.8%, the measured result is below the 99.9% objective for that window. Report both facts separately: the service recovered in the short interval, but the accumulated objective is currently missed. Do not infer the remaining error budget without the SLO calculation and exact accounting policy.
:::

```oca-lab
{
  "id": "pca-prom-008-decision",
  "type": "branch",
  "title": "Review the checkout objective",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "The 30-day checkout SLI is 96.8% against a 99.9% SLO. The service recovered after a five-minute 92% interval. What should the incident update say?",
      "choices": [
        {
          "label": "State that the measured 30-day result is below target and note that the short interval recovered.",
          "next": "resolution",
          "verdict": "best",
          "outcome": "Monthly result is below target",
          "explain": "The windowed SLI is below its objective. Reporting the interval separately preserves the time-window distinction."
        },
        {
          "label": "Declare the monthly objective met because the service recovered within five minutes.",
          "verdict": "avoid",
          "outcome": "Short recovery treated as monthly success",
          "explain": "The brief recovery does not erase the measured 30-day result below target."
        }
      ]
    },
    "resolution": {
      "prompt": "The on-call asks for an immediate remediation decision. The evidence contains no error-budget policy, cause analysis, or current error rate beyond the two stated windows. What is the safe next action?",
      "choices": [
        {
          "label": "Deploy a timeout increase immediately because every checkout SLO breach is caused by timeouts.",
          "verdict": "avoid",
          "outcome": "Speculative change is rejected",
          "explain": "The evidence does not establish a timeout cause. A speculative change can add risk and obscure diagnosis."
        },
        {
          "label": "Record the breach, verify the SLI calculation and agreed window, then investigate causes before proposing a change.",
          "verdict": "best",
          "outcome": "Evidence and cause remain explicit",
          "explain": "This preserves evidence and avoids an ungrounded production change."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Calling a target an indicator.** The indicator is the measurement; the objective is the desired value or range.
- **Treating an SLO as a contract.** Read the SLA for external commitments, exclusions, and remedies.
- **Using infrastructure health as a proxy for user success.** Measure a behavior users actually need where possible.
- **Changing the denominator to hide failures.** Define exclusions before incidents and keep them stable.
- **Alerting on every cause.** Prefer actionable user symptoms, then use dashboards to locate causes.
- **Publishing a percentage without its window.** Include the population, time period, and calculation method.
:::

:::exam-lens Exam focus
- Define an SLI as a quantitative measure of service behavior.
- Distinguish an SLO target from an SLA commitment.
- Identify the numerator, denominator, population, and measurement window in a reliability objective.
- Explain how an error budget follows from a target below 100%.
- Connect Prometheus metrics and alerts to measurement while keeping policy and contracts with service owners.
:::

## Summary

- An SLI measures an aspect of service delivered to users.
- An SLO sets a target or range for an SLI over a stated window.
- An SLA records an external commitment and often its consequences.
- A useful objective defines its population, good event, denominator, and time window.
- Metrics, dashboards, and alerts support decisions but do not define the contract.
