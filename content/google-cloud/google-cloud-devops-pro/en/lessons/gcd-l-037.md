---
id: gcd-l-037
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-5.1
lang: en
title: Diagnose application performance with telemetry and recommendations
summary: Use application level telemetry and reviewed recommendations to improve performance safely.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/monitoring/docs/about-application-monitoring
  title: Application Monitoring overview
  checked: '2026-12-13'
  expect:
  - application observability
  - traffic, latency, and error rate golden signals
- url: https://docs.cloud.google.com/recommender/docs/quickstart-active-assist
  title: Find recommendations with Active Assist
  checked: '2026-12-13'
  expect:
  - categorized by value pillar
  - impacts are assessed by a reviewer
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
A regional ticketing company reports slow checkout after moving several services to Google Cloud. The infrastructure dashboard shows healthy virtual machines, but customers still experience intermittent delays. The platform team needs to connect user facing symptoms to the affected service, then decide whether an optimization recommendation is safe to apply.
:::

## What you need to know

### Start with the application

Infrastructure metrics describe resources. Application performance monitoring starts with the service and follows its dependencies. Google Cloud Application Monitoring presents registered App Hub applications, services, and workloads with dashboards and a topology view. This helps an operator move from a customer visible symptom toward the resource or dependency that may explain it. The view is only as useful as the application model and telemetry available to it. Register services and workloads, configure an observability scope, and instrument application generated telemetry where needed.

A useful investigation begins with a defined question. For example, did checkout latency rise for all regions, or only one workload? Did request volume change at the same time? Did the error rate rise, or are successful requests simply slower? Traffic, latency, and errors are commonly called golden signals because they expose different failure modes. A saturated dependency may increase latency before it produces errors. A failed deployment may increase errors while traffic remains steady. A traffic spike can expose capacity limits even when each individual request remains healthy.

Metrics need a time window and a population. A mean latency can hide a small set of very slow requests, so inspect distributions and percentiles when available. Compare the same service before and after the change, and segment by region, version, or workload where labels allow. Correlation is a lead, not proof: a simultaneous CPU increase does not establish that CPU caused a latency regression. Trace spans can show where time was spent across an instrumented request path. Logs can provide specific failure details, while metrics show the rate and scale of a condition.

### App level view and resource view

Application Monitoring dashboards can bring together logs, metrics, and trace data from supported infrastructure. Its topology view represents traffic among application components. This changes the initial navigation: instead of searching a project for an unfamiliar instance, begin with the application and inspect its services and dependencies. You still need resource level tools when a trace or metric points to a specific VM, cluster, database, or network path.

Application labels allow telemetry to be filtered around an App Hub application when the supported instrumentation and infrastructure are configured. They do not automatically appear on every arbitrary metric or trace. If a dashboard lacks expected data, check whether the workload is registered, whether the right host or management project is selected, whether the observability scope includes the relevant project, and whether the app was instrumented with the required resource attributes. Absence of a chart is not evidence that the workload has no issue.

### Active Assist recommendations

Active Assist surfaces recommendations from supported recommenders. Recommendations can identify opportunities involving cost, reliability, security, performance, management, or sustainability. A recommendation describes an observation and a potential action. It is not a change approval. Open its details, identify the affected resource and the evidence, then assess application impact and organizational requirements. A smaller machine type may reduce spend but worsen queueing during a peak. Removing an apparently idle resource may disrupt a scheduled process that was not active during the measurement period.

The recommendation list can be empty for several reasons. The viewer may lack the Recommender Viewer permission, the project may not have active eligible services, or the services may not have run long enough to generate a recommendation. Review scope and permissions before concluding that there are no opportunities. Some recommendations are applied from the resource service page or API rather than directly in Active Assist. Track the decision, owner, validation measure, and rollback path whether the team applies or dismisses the item.

| Evidence source | Best first use | Limitation to remember |
|---|---|---|
| Application dashboard | Find affected service and compare golden signals | Depends on registration, scope, and telemetry |
| Trace spans | Locate time spent across an instrumented request path | Missing instrumentation leaves gaps |
| Resource metrics | Test hypotheses about a VM, cluster, or service | A resource metric alone may not represent user experience |
| Active Assist | Find a documented optimization opportunity | Recommendation requires contextual review |

## How it works in practice

The checkout team sees a latency increase after a new catalog release. First select the App Hub host or management project and open Application Monitoring. Choose the checkout application, then compare the affected service's latency, traffic, errors, alerts, and traces over the release window. Filter by version and region if those labels are present. If checkout spans show most time in a catalog call, inspect that service's own telemetry rather than increasing checkout capacity blindly.

Next, validate the hypothesis with an independent signal. Compare catalog request latency and error rate with its resource metrics. Check deployment events and relevant logs around the same interval. If only one region is affected, compare its dependency path with a healthy region. Write down what would falsify the hypothesis. For example, if catalog latency is unchanged while checkout spans spend more time in payment authorization, the catalog is unlikely to be the principal cause.

The team then opens Active Assist and finds a recommendation to resize an overprovisioned database instance. They inspect the observation window, utilization pattern, affected resource, and estimated impact. They check peak hour metrics, planned seasonal load, and the database's role in checkout. A low average CPU value is insufficient if memory pressure or connection limits are high. The database owner reviews the proposal and agrees to a staged change in a maintenance window.

Before applying, record a baseline for checkout latency, database saturation, and error rate. Define a rollback threshold and verify that the previous configuration can be restored. Apply the recommendation through the documented service workflow, then compare the same measures during representative traffic. If latency or errors worsen, roll back and update the recommendation record with the reason. This turns the recommendation into a controlled experiment rather than an automatic optimization.

For an incident where the chart is empty, the order of checks matters. Confirm the selected project, application registration, observability scope, permissions, and instrumentation. Then inspect project-level metrics and traces to determine whether data exists outside the app dashboard. This separates a telemetry setup problem from a service performance problem and avoids making a capacity change from incomplete evidence.

```oca-lab
{
  "id": "gcd-037-recommendation-review",
  "title": "dependency regression and recommendation",
  "type": "branch",
  "start": "node-1",
  "nodes": {
    "node-1": {
      "prompt": "The affected route’s error rate rose after a dependency update; an Active Assist recommendation also proposes a resource adjustment and has no reviewer assessment. What should the operator verify?",
      "choices": [
        {
          "label": "Apply the resource recommendation immediately because it is categorized as valuable.",
          "verdict": "avoid",
          "outcome": "A second variable changes before the regression is understood.",
          "explain": "Immediate application skips review and does not test the dependency evidence."
        },
        {
          "label": "Compare route traces and release timing, then review the recommendation’s assumptions and impact before a controlled test.",
          "verdict": "best",
          "outcome": "The review separates the release timeline from the sizing proposal.",
          "explain": "Route-level telemetry and the release provide competing evidence. Review and test before applying a recommendation with unassessed impact.",
          "next": "node-2"
        }
      ]
    },
    "node-2": {
      "prompt": "The test confirms the dependency rollback removes the errors, while the recommendation remains unrelated to the route. What is the next step?",
      "choices": [
        {
          "label": "Record the rollback evidence and route the recommendation for separate owner review.",
          "verdict": "best",
          "outcome": "The incident record retains a clear before-and-after comparison.",
          "explain": "One change isolated the cause. Bundling an unrelated adjustment would weaken attribution and add unverified impact."
        },
        {
          "label": "Apply the resource change too so both suspected causes are removed.",
          "verdict": "avoid",
          "outcome": "The resource change introduces another untested risk.",
          "explain": "Recovery already followed the rollback. Evaluate the sizing proposal under a separate change plan."
        }
      ]
    }
  }
}
```

:::predict Application Monitoring shows a 30% error-rate increase for one route; a recommendation proposes a resource change, but its impact has not been reviewed and the error began with a new dependency version. What is the safe next step?
Correlate the route error with dependency telemetry and release timing, then review the recommendation’s assumptions and impact before testing a reversible change.
:::

:::warning Common pitfalls
- **Starting with a VM chart for every symptom.** Begin from the application and follow the affected dependency.
- **Treating a recommendation as an instruction.** Review the evidence and workload context before applying it.
- **Using averages alone.** Check distributions and affected populations when the telemetry supports them.
- **Assuming missing telemetry means healthy service.** Verify registration, scope, permissions, and instrumentation.
- **Changing capacity without a baseline.** Define a user facing success measure and rollback condition first.
:::

:::exam-lens Exam focus
- Choose application centered monitoring when a resource list does not explain user impact.
- Use traffic, latency, and error signals together to narrow a performance hypothesis.
- Recognize the role of App Hub registration, telemetry, and observability scope.
- Evaluate an Active Assist recommendation against workload and reliability needs.
:::

## Summary

- Application Monitoring connects an application view to its services, workloads, and telemetry.
- Golden signals answer different questions and should be compared over a relevant interval.
- Traces help locate time across instrumented request paths; metrics and logs add supporting evidence.
- Recommendations are opportunities for review, not automatic approvals.
- Validate changes with a baseline, owner, success measure, and rollback plan.
