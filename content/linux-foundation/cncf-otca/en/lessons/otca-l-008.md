---
id: otca-l-008
exam: cncf-otca
objective_ids:
- cncf-otca-1.4
lang: en
title: Evaluate reliability indicators against user impact
summary: Interpret service indicators and objectives without confusing availability, activity, and successful user
  outcomes.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/concepts/observability-primer/
  title: Observability primer (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - Reliability answers the question
  - A good SLI measures your service from the perspective of your users
  - attaching one or more SLIs to business value
- url: https://opentelemetry.io/docs/concepts/signals/metrics/
  title: Metrics (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - Metrics
  - measurement
- url: https://opentelemetry.io/docs/concepts/signals/
  title: Signals (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - metrics
  - logs
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
---

:::brief Scenario
A public library’s digital services team receives complaints that patrons cannot renew books during the evening rush. Infrastructure dashboards show all web instances running and CPU below its alert threshold. The service owner asks whether the service met its reliability target and what evidence should guide a change window. The analyst must choose measures that reflect patron experience, not just machine activity.
:::

## What you need to know

### Define the service behavior that matters

Reliability is about whether a service does what users expect. A process can be running while a critical action fails. A web server may return a page successfully, yet a renewal can be rejected by an overloaded catalog dependency or silently remain incomplete. Start by describing a user-visible operation in terms that an operator and service owner can verify. For this case, a useful outcome might be a completed renewal request that returns a confirmation and updates the item’s due date.

An indicator is a measurement of service behavior. The indicator should represent the service from the user’s perspective. A target attached to one or more indicators communicates an objective for reliability. These concepts answer different questions: the indicator says what is measured, while the objective says what level the organization intends to achieve. A target is useful only when its measurement window, eligible events, and success criteria are clear.

### Select a denominator and success condition

For a request-based service, an outcome ratio can be expressed as successful eligible renewals divided by all eligible renewal attempts in a defined window. The team must define what counts as eligible and successful. Exclude health checks and retries that do not represent separate patron intent, or they may distort the rate. A request that times out after the catalog changed state is ambiguous and should be investigated before being classified. The metric definition is operational policy, not a cosmetic dashboard choice.

Latency needs an explicit boundary too. “Fast” could mean a response from the web tier or the complete renewal result. If the patron sees a spinner until the database confirms the update, measuring only the first response can create a healthy graph while the complete operation is broken. Use a distribution or threshold count to understand how many eligible actions exceed a user-relevant limit. A single average can look normal when a small but important group experiences long delays.

### Pair outcome and diagnostic measures

Outcome indicators help assess user impact. Diagnostic metrics explain where to investigate: request volume, errors by dependency, queue depth, process resource use, and duration distributions can reveal likely contributors. Traces provide request paths and timing across services. Logs give event details such as a validation result or database timeout. Together, they support an explanation, but infrastructure measures do not replace the outcome measure.

The analysis must match the population under discussion. A global success ratio may hide an evening-only problem, a branch-specific issue, or a client version that sends a different request. Segment only by attributes that are useful, available, and safe to retain. High-cardinality values such as individual patron identifiers can create cost and privacy risk. Prefer bounded attributes such as service, region, operation, and outcome category. Never put personal library data into telemetry merely to make a chart more specific.

### Interpret change over time

Compare the incident period with a relevant baseline. A daily average can hide predictable evening load, so compare similar time periods and account for changes in traffic volume. If the denominator changes sharply, a percentage may move even when the absolute number of failures does not. Review both rates and counts. Check whether collection gaps, exporter failures, or a deployment changed the available data. A sudden drop in recorded requests can mean the service improved, or the telemetry pipeline stopped receiving events.

| Measure | What it tells the service owner | What it cannot establish alone |
|---|---|---|
| Completed action ratio | Share of eligible journeys that succeeded | Which component caused failures |
| Duration threshold ratio | Share of journeys that met a response target | Whether patrons received the intended result |
| CPU or memory | Resource pressure on a process or host | Whether a patron’s renewal completed |
| Dependency error count | Failures observed at a dependency boundary | Whether all errors affected user-visible operations |
| Trace duration by span | Where one sampled request spent time | How common that path was across all traffic |

### Use objectives to guide decisions

An objective helps the organization choose tradeoffs and communicate service health. It is not a guarantee that every request succeeds. If the objective is currently met, a team may still investigate a severe failure concentrated in one branch. If it is missed, a team should identify which user outcome drove the miss and prioritize a response. Avoid turning every internal metric into an objective. Too many targets distract from the outcomes that matter and create alert fatigue.

## How it works in practice

The library team first writes down the renewal sequence: a patron submits a renewal, the service checks eligibility, updates the catalog, and returns a confirmation. It defines an eligible event as a patron initiated renewal attempt, excluding synthetic probes. Success requires the catalog update and confirmation. A timeout without a confirmed update is classified as unresolved until the team can determine whether the operation completed. This avoids counting a fast error response as a successful experience.

The analyst compares two evening periods with similar traffic. In both, instance count and CPU remain within normal operating range. The completion ratio falls in the newer period, while the duration distribution shows a larger share of requests beyond the team’s chosen user-facing threshold. Dependency metrics show a rise in catalog write latency. These observations establish that the issue affects the renewal outcome and is consistent with a slow catalog path. They do not prove why the write latency increased.

To investigate, the analyst selects a set of slow traces from the affected interval and confirms that the renewal operation’s catalog child span accounts for most elapsed time. Correlated logs show lock-wait timeouts for some requests. The team compares this evidence with a healthy period and inspects a recent index maintenance change. If the timing aligns, the change is a plausible contributor. The team still validates the relationship with the database owner before changing production settings.

For the change window, the service owner approves a reversible adjustment to the maintenance schedule and defines a rollback trigger. The team watches the user outcome ratio, the duration distribution, and catalog write latency during and after the change. It also confirms that request volume and telemetry ingestion remain stable. If the diagnostic metrics improve but the renewal result does not, the work is not complete. The outcome indicator remains the acceptance measure.

An incident summary can state: “Evening renewal completion declined compared with the prior comparable period. Slow sampled traces place most delay in catalog writes, and associated logs include lock-wait timeouts. We moved index maintenance outside the rush period. Completion ratio and duration returned toward baseline during the next comparable window; we will continue monitoring.” The final statement describes measured evidence without claiming that correlation alone proved the cause.

This approach also guides alert design. Alert on a user-impacting symptom when enough events exist to make the signal meaningful. Pair it with a diagnostic view that can explain likely location. For low-volume services, a percentage alone can be noisy because a small number of attempts changes the ratio substantially. Show the count and choose a window that gives responders actionable evidence. A dashboard should identify its time range, filters, numerator, denominator, and data delay so a reviewer can interpret it correctly.

### Evidence review and decision

During the next evening shift, the analyst compares 120 eligible renewals with the prior comparable shift. The dashboard reports 111 successes now and 118 previously, while CPU remains similar. Before opening a change, check whether the denominator and collection coverage stayed stable. The leading explanations are a catalog slowdown, a changed eligibility rule, or missing telemetry. A trace sample with slow catalog writes and matching timeout logs supports the first explanation; the unchanged request count weakens the collection-gap explanation. The maintenance schedule change is accepted only after the next comparable shift shows recovery in completed renewals, with request volume still present.

```oca-lab
{
  "id": "otca-008-evidence-branch",
  "type": "branch",
  "title": "Evaluate the renewal reliability incident",
  "prompt": "Use the incident evidence to select the best next operational decision at each step.",
  "start": "step-one",
  "nodes": {
    "step-one": {
      "prompt": "Patrons report failed evening renewals. The latest window has 120 eligible attempts and 111 confirmed completions; the comparable prior window had 120 and 118. Host CPU is unchanged. Choose the next investigation step.",
      "choices": [
        {
          "label": "Compare the renewal definition and ingestion counts, then inspect slow renewal traces and catalog write logs for the affected window.",
          "explain": "The stable denominator and present events make an outcome regression credible. Traces and logs can distinguish a catalog delay from a changed rule or a collection gap.",
          "next": "outcome-check",
          "verdict": "best",
          "outcome": "Evidence based decision selected"
        },
        {
          "label": "Raise CPU capacity because every reliability incident is caused by host saturation.",
          "explain": "CPU is unchanged and does not identify the failing user operation. Capacity changes without evidence could leave the catalog path untouched.",
          "verdict": "avoid",
          "outcome": "Unsupported decision avoided"
        }
      ]
    },
    "outcome-check": {
      "prompt": "Evidence shows slow catalog writes and lock-wait timeouts, while counts remain stable. What should the change window test?",
      "choices": [
        {
          "label": "Declare success when CPU drops, even if renewal confirmations remain low.",
          "explain": "Resource use is diagnostic evidence. The ticket concerns completed renewals, so an unchanged user outcome means the issue remains.",
          "verdict": "avoid",
          "outcome": "Unsupported decision avoided"
        },
        {
          "label": "Move index maintenance outside the evening rush, then compare completion ratio, latency distribution, and ingestion volume in the next comparable window.",
          "explain": "This tests the supported explanation and keeps the user outcome as acceptance evidence. Stable ingestion helps rule out a telemetry-only improvement.",
          "verdict": "best",
          "outcome": "Evidence based decision selected"
        }
      ]
    }
  }
}
```

:::predict The renewal rate fell while CPU stayed steady, and catalog latency rose. What evidence best separates a real user impact from a changed denominator or telemetry gap?
Check eligible attempt counts and collection coverage first, then compare completed renewals with slow traces and catalog timeout logs. This tests the outcome and the two competing explanations before the team changes capacity.
:::

:::warning Common pitfalls
- **Using host health as a proxy for user success.** Measure the completed action that patrons need.
- **Leaving the denominator undefined.** Specify eligible attempts, exclusions, and handling of ambiguous outcomes.
- **Relying on averages.** Inspect distributions and threshold counts to find slow subsets.
- **Treating a target as a diagnostic cause.** Objectives describe desired performance; traces, logs, and component metrics help investigate causes.
- **Ignoring traffic and collection changes.** Compare counts and verify telemetry ingestion before interpreting a rate shift.
- **Adding personal identifiers to telemetry.** Use bounded operational attributes and follow privacy controls.
:::

:::exam-lens Exam focus
- Distinguish a service indicator from an objective applied to that indicator.
- Select user-centered success and latency measures for a stated service operation.
- Explain why infrastructure health alone does not demonstrate user-visible reliability.
- Combine outcome measures with traces, logs, and diagnostic metrics while preserving uncertainty.
:::

## Summary

- Define reliability in terms of the user result the service promises.
- Document eligibility, success, denominator, time window, and latency boundary.
- Pair outcome measures with diagnostic telemetry to investigate changes.
- Compare like periods and verify that traffic and collection remain comparable.
- Use the outcome measure to judge whether an operational change helped users.
