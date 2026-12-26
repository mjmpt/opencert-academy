---
id: cnpa-l-027
exam: cnpa
exam_version: Current CNCF CNPA curriculum, unversioned
objective_ids:
- cnpa-6.1
lang: en
title: Measure platform efficiency through developer outcomes
summary: Establish a balanced baseline that connects platform friction, developer time, and service outcomes.
origin: ai-draft
sources:
- url: https://dora.dev/capabilities/
  title: DORA capabilities catalog
  checked: '2026-12-13'
  expect:
  - Make it easy for developers to find, reuse, and change code
  - Find out about the importance of ensuring your people have the tools and resources to do their job
- url: https://dora.dev/guides/dora-metrics/
  title: DORA software delivery performance metrics
  checked: '2026-12-13'
  expect:
  - Technology-driven teams need ways to measure performance
  - best suited for measuring one application or service at a time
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
A regional health software company has a platform team of six supporting forty application teams. Leadership says the internal platform should make routine work easier, but the only dashboard reports cluster uptime and monthly cloud spend. Developers still wait several days for a test namespace, and teams create their own deployment scripts. The platform lead needs measures that reveal where the service helps, where work is blocked, and whether a change improved delivery without hiding reliability problems.
:::

## What you need to know

### Efficiency is a relationship, not a single count

Platform efficiency concerns how effectively platform effort and resources help product teams deliver and operate software. A raw count of clusters, templates, or portal visits describes activity. It does not show whether an engineer finished a useful task, whether the result met a service need, or whether the platform reduced avoidable effort. Start from a developer workflow such as creating a development environment, deploying a service, requesting a database, or finding an approved service owner. Measure how long the workflow takes, how often it succeeds without help, and where a person must stop to ask for assistance.

Productivity is similarly broader than commits or tickets closed. Those counts can rise when work is split into smaller records or when difficult maintenance work is avoided. A useful measure connects effort to an outcome: time from an approved request to a usable environment, number of handoffs before a deployment, or share of teams that can complete a standard task independently. Pair these measures with service quality and developer feedback. A faster workflow that routinely creates insecure or unstable services is not an improvement.

### Define the unit and the boundary

A metric needs a clear population, event definition, time window, and owner. If measuring environment lead time, define the start event precisely. It might be the moment an approved request enters the queue, not when someone later begins work. Define completion as a verified usable environment, not merely a successful API response. Include canceled requests only according to a documented rule. Otherwise, a team can appear faster by excluding the longest requests after the fact.

Choose a level that supports action. A service team can diagnose a slow build or approval path. A platform team can compare standard workflows in one platform offering. An organization-wide average can conceal that one regulated service has approvals or operational needs that differ from a simple web service. Segment carefully by workflow or service class, and preserve the context needed to interpret each figure. DORA also advises applying its delivery metrics in the context of an individual application or service rather than blending unlike systems.

### Combine leading signals with outcomes

Outcome measures show what already happened. Examples include successful self-service completion, deployment failures, or time to recover a workflow. Leading signals can help explain what may happen next: queue age, review wait, flaky test rate, documentation search failures, or the percentage of templates with a current owner. These signals do not prove an outcome by themselves. A shorter queue may mean that requests are being rejected sooner, not that developers are unblocked.

Use a small set of complementary indicators. A balanced view might include task completion time, first-pass success, platform service reliability, adoption by eligible teams, and a short developer feedback measure. Cost per environment can be useful when the environment definition and lifecycle are consistent. It becomes misleading if one team has long-running test data environments and another creates short-lived review instances. Explain the denominator and exclusions alongside the result.

### Interpret measures with qualitative evidence

Numbers tell you where to investigate. Interviews, support-ticket themes, and short task walkthroughs can explain why a number moved. If an environment request takes two days, inspect whether the wait is caused by an approval, missing quota, unclear documentation, or a failing automation step. Each cause suggests a different intervention. Do not infer that a portal is effective because it receives traffic. Ask whether users complete the intended task and whether they return to manual work afterward.

Use a baseline before changing the workflow. Record the measurement definition, source system, time period, and known gaps. After changing a template or API, compare an equivalent period and user group. Look for side effects in related measures. If faster provisioning increases idle resources, the platform may have moved effort from developers to cloud spend. If a new approval reduces failures but increases wait time, discuss the risk tradeoff with service owners rather than hiding one side of it.

### Comparison of measure types

| Measure | Example question it answers | Limitation to check |
|---|---|---|
| Activity | How many templates were published? | Publication does not prove use or value |
| Flow | How long from request to usable environment? | Start and completion events must be consistent |
| Quality | How often does a standard deployment succeed first time? | Success must include a meaningful health check |
| Experience | Can a developer complete the task without help? | Survey responses can underrepresent quiet users |
| Cost and capacity | What does a typical short-lived environment consume? | Workloads and retention policies may differ |

## How it works in practice

The company selects one common workflow: a team requests a preview environment for a pull request. The platform group maps the actual steps before choosing a dashboard metric. A request is accepted by an API, a policy check runs, the namespace and dependencies are provisioned, and a readiness test reports the endpoint. The team records timestamps for accepted request and readiness, plus outcome codes for success, policy rejection, quota failure, and automation failure. It does not collect source code or personal keystrokes.

For an initial month, the team measures 120 eligible requests. Median time to readiness is 38 minutes, the 90th percentile is 5 hours, and 82 percent complete without a support ticket. These figures suggest a long tail, but they do not yet identify cause. The team groups only the slow requests by outcome and finds that most are waiting for an unclear ownership approval. A second group fails because the sample template references a retired image. The response is to make ownership explicit in the service catalog and update the template image, not to set a target that rewards closing requests early.

The platform lead documents the indicator contract:

```text
Workflow: pull request preview environment
Start: accepted request timestamp
Complete: readiness check returns healthy endpoint
Population: requests using supported templates
Report: median and 90th percentile by service class
Pair with: first-pass success, support-ticket rate, cost per environment
```

The team then runs a two-week pilot with a clear owner field and a maintained template. It compares eligible requests with the prior period, checks whether the same services and business hours are represented, and reads support-ticket samples. It also checks cleanup completion so faster creation does not leave abandoned environments. The result is reviewed with application teams. If the task is faster but the endpoint is less reliable, the team does not declare success.

This workflow turns measurement into a learning loop. The platform team picks a bottleneck, makes a limited change, and observes several outcomes. It publishes the definition with the chart so consumers can challenge the calculation. When an instrumentation gap is found, the team records it and avoids presenting an incomplete number as exact. A measure is useful when it helps a named group choose a next action.

:::predict Median preview readiness improved from 42 to 31 minutes, while support tickets rose from 8 to 19. Queue age fell, but tickets mention repeated cleanup failures. What evidence should the platform lead examine before calling the change an efficiency improvement?
Compare the number of previews in each period, the proportion that failed cleanup and the time users and support staff spent resolving them. A faster median can coexist with more cleanup work. Trace a sample of tickets back to the affected previews to measure that cost.
:::

:::warning Common pitfalls
- **Counting portal visits as adoption.** Track completed tasks and ask whether users return to manual paths.
- **Using ticket closure time without a stable start event.** Define when the clock begins and what counts as completion.
- **Publishing one average for every workload.** Segment unlike services and preserve their operating context.
- **Optimizing speed alone.** Pair flow time with reliability, security, cost, and developer experience.
- **Turning a diagnostic into an individual quota.** Use measures to improve the system, not rank people by activity counts.
- **Building a large telemetry system before checking the question.** Start with data that supports the next decision and improve instrumentation as needed.
:::

:::exam-lens Exam focus
- Distinguish a platform activity count from a measure of developer or service outcome.
- Define a metric with a consistent event boundary, population, and reporting window.
- Pair efficiency measures with quality and reliability signals.
- Use qualitative evidence to explain a metric change before selecting an intervention.
- Interpret results at a level where the team can act, retaining context across service types.
:::

## Summary

- Platform efficiency describes how platform capabilities help teams complete useful work with acceptable quality and effort.
- A metric needs an explicit unit, population, start event, completion event, and time window.
- Flow, quality, experience, and cost measures answer different questions and should be interpreted together.
- Baselines and comparable follow-up periods make changes easier to evaluate.
- Metrics guide investigation; developer feedback and operational evidence explain what to change.
